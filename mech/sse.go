package mech

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

const (
	initialBackoff = 3 * time.Second
	maxBackoff     = 60 * time.Second
)

// Stream describes one SSE source.
type Stream struct {
	Name      string
	URL       string
	VerifyTLS bool
}

// RunStream subscribes to one stream until ctx is cancelled, reconnecting with
// exponential backoff. onKill is called only for killed events whose victim is
// a player.
func RunStream(
	ctx context.Context,
	st Stream,
	onKill func(name, raw string, ev *Event),
	sentCount func() int64,
) {
	// Each stream owns its context; any failure only terminates this attempt
	// and is retried in the background without affecting other streams.
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		// verify_tls: false is an explicit opt-out for self-signed endpoints.
		TLSClientConfig: &tls.Config{InsecureSkipVerify: !st.VerifyTLS}, //nolint:gosec
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport}

	backoff := initialBackoff
	for {
		if streamCtx.Err() != nil {
			return
		}

		log.Printf("[%s] connect %s (verify_tls=%t)", st.Name, st.URL, st.VerifyTLS)
		opened, err := consumeStreamSafe(streamCtx, client, st, onKill, sentCount)
		if streamCtx.Err() != nil {
			return
		}

		if opened {
			backoff = initialBackoff
		}
		if err != nil {
			log.Printf("[%s] stream error: %v; reconnect in %ds", st.Name, err, int(backoff/time.Second))
		} else if opened {
			log.Printf("[%s] stream closed; reconnect in %ds", st.Name, int(backoff/time.Second))
		}

		timer := time.NewTimer(backoff)
		select {
		case <-streamCtx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}

		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}

func consumeStreamSafe(
	ctx context.Context,
	client *http.Client,
	st Stream,
	onKill func(name, raw string, ev *Event),
	sentCount func() int64,
) (opened bool, err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[%s] stream panic: %v\n%s", st.Name, r, debug.Stack())
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return consumeStream(ctx, client, st, onKill, sentCount)
}

func consumeStream(
	ctx context.Context,
	client *http.Client,
	st Stream,
	onKill func(name, raw string, ev *Event),
	sentCount func() int64,
) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, st.URL, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Accept", "text/event-stream")

	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	log.Printf("[%s] stream open %d", st.Name, resp.StatusCode)

	reader := bufio.NewReader(resp.Body)
	for {
		line, readErr := reader.ReadString('\n')
		if len(line) > 0 {
			line = strings.TrimRight(line, "\r\n")
			handleSSELine(st.Name, line, onKill, sentCount)
		}
		if readErr != nil {
			if readErr == io.EOF {
				return true, nil
			}
			return true, readErr
		}
	}
}

func handleSSELine(
	name, line string,
	onKill func(name, raw string, ev *Event),
	sentCount func() int64,
) {
	if strings.HasPrefix(line, ":") {
		if strings.HasPrefix(line, ": tick") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				if tick, err := strconv.Atoi(fields[len(fields)-1]); err == nil {
					sent := int64(0)
					if sentCount != nil {
						sent = sentCount()
					}
					log.Printf("[%s] heartbeat tick=%d sent=%d", name, tick, sent)
				}
			}
		}
		return
	}

	if !strings.HasPrefix(line, "data: ") {
		return
	}
	raw := strings.TrimPrefix(line, "data: ")

	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		log.Printf("[%s] bad frame: %.120s", name, line)
		return
	}
	if ev.Type != "killed" {
		return
	}

	log.Printf("[%s] kill: %s", name, raw)
	if !ev.KilledIsPlayer() {
		log.Printf("[%s] skip: 不是玩家被击杀", name)
		return
	}
	onKill(name, raw, &ev)
}
