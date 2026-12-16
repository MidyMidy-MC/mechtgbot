package tgbot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Options configures a Telegram sender.
type Options struct {
	Token    string
	ChatID   int64
	APIBase  string
	Proxy    string
	Retry    int
	Interval time.Duration
	DryRun   bool
}

// Bot sends messages to Telegram using the Bot API sendMessage endpoint.
type Bot struct {
	token    string
	chatID   int64
	apiBase  string
	retry    int
	interval time.Duration
	dryRun   bool
	client   *http.Client

	sendMu   sync.Mutex
	lastSent time.Time
	sent     atomic.Int64
}

// User is the subset of the Telegram User object returned by getMe.
type User struct {
	ID        int64  `json:"id"`
	IsBot     bool   `json:"is_bot"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
}

// New creates a Telegram sender. Token may be empty when DryRun is true.
func New(opts Options) (*Bot, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if opts.Proxy != "" {
		u, err := url.Parse(opts.Proxy)
		if err != nil {
			return nil, fmt.Errorf("parse proxy %q: %w", opts.Proxy, err)
		}
		transport.Proxy = http.ProxyURL(u)
	}

	return &Bot{
		token:    opts.Token,
		chatID:   opts.ChatID,
		apiBase:  strings.TrimRight(opts.APIBase, "/"),
		retry:    opts.Retry,
		interval: opts.Interval,
		dryRun:   opts.DryRun,
		client:   &http.Client{Transport: transport},
	}, nil
}

// GetMe calls the Telegram getMe endpoint and returns the bot identity.
func (b *Bot) GetMe(ctx context.Context) (*User, error) {
	if b.token == "" {
		return nil, fmt.Errorf("bot token is empty")
	}

	endpoint := fmt.Sprintf("%s/bot%s/getMe", b.apiBase, b.token)
	reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	resp, err := b.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return nil, err
	}

	var result struct {
		OK          bool   `json:"ok"`
		Result      User   `json:"result"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("tg getMe decode: %w", err)
	}

	if resp.StatusCode != http.StatusOK || !result.OK {
		if result.Description != "" {
			return nil, fmt.Errorf("tg getMe error %d: %s", resp.StatusCode, result.Description)
		}
		return nil, fmt.Errorf("tg getMe error %d: %s", resp.StatusCode, truncate(string(respBody), 200))
	}
	return &result.Result, nil
}

// Sent returns the number of messages successfully sent (including dry-run).
func (b *Bot) Sent() int64 {
	return b.sent.Load()
}

// Send sends one message. It serializes calls and enforces the global minimum
// interval between messages.
func (b *Bot) Send(ctx context.Context, text string) bool {
	b.sendMu.Lock()
	defer b.sendMu.Unlock()

	if !b.lastSent.IsZero() {
		if wait := b.interval - time.Since(b.lastSent); wait > 0 {
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return false
			case <-timer.C:
			}
		}
	}
	b.lastSent = time.Now()

	if b.dryRun {
		log.Printf("[dry-run] would send: %q", text)
		b.sent.Add(1)
		return true
	}

	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", b.apiBase, b.token)
	payload := map[string]any{
		"chat_id":                  b.chatID,
		"text":                     text,
		"disable_web_page_preview": true,
	}

	for attempt := 0; attempt < b.retry; attempt++ {
		if attempt > 0 {
			delay := time.Duration(2*attempt) * time.Second
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return false
			case <-timer.C:
			}
		}

		err := b.trySend(ctx, endpoint, payload)
		if err == nil {
			b.sent.Add(1)
			return true
		}
		log.Printf("tg send fail (%d/%d): %v", attempt+1, b.retry, err)
	}
	return false
}

func (b *Bot) trySend(ctx context.Context, endpoint string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := b.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return err
	}

	var result struct {
		OK bool `json:"ok"`
	}
	_ = json.Unmarshal(respBody, &result)

	if resp.StatusCode == http.StatusOK && result.OK {
		return nil
	}
	return fmt.Errorf("tg error %d: %s", resp.StatusCode, truncate(string(respBody), 200))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
