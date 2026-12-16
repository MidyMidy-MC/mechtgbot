package tgbot

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/MidyMidy-MC/mech-notice-bot/mech"
)

// Notifier wires multiple SSE streams to the renderer and Telegram sender.
type Notifier struct {
	streams  []mech.Stream
	renderer *mech.Renderer
	dedup    *mech.Deduper
	bot      *Bot
}

// NewNotifier builds a notifier with per-stream dedup scoped by stream name.
func NewNotifier(streams []mech.Stream, renderer *mech.Renderer, bot *Bot) *Notifier {
	return &Notifier{
		streams:  streams,
		renderer: renderer,
		dedup:    mech.NewDeduper(60 * time.Second),
		bot:      bot,
	}
}

// Run starts one goroutine per stream and blocks until ctx is cancelled.
func (n *Notifier) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for _, st := range n.streams {
		wg.Add(1)
		go func(st mech.Stream) {
			defer wg.Done()
			mech.RunStream(ctx, st, func(stream, _ string, ev *mech.Event) {
				n.onKill(ctx, stream, ev)
			}, n.bot.Sent)
		}(st)
	}
	wg.Wait()
}

func (n *Notifier) onKill(ctx context.Context, stream string, ev *mech.Event) {
	if n.dedup.IsDuplicate(stream, ev) {
		log.Printf("[%s] skip: 重复击杀（本路已发过）", stream)
		return
	}

	text := n.renderer.Render(ev)
	if len(n.streams) > 1 {
		text = fmt.Sprintf("【%s服】%s", stream, text)
	}

	if !n.bot.Send(ctx, text) {
		log.Printf("[%s] send failed", stream)
	}
}
