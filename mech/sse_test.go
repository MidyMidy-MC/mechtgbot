package mech

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHandleSSELine(t *testing.T) {
	var events []*Event
	var raws []string
	onKill := func(name, raw string, ev *Event) {
		events = append(events, ev)
		raws = append(raws, raw)
	}
	sent := func() int64 { return 7 }

	handleSSELine("nic", ": mech kills", onKill, sent)
	handleSSELine("nic", ": tick 42", onKill, sent)
	handleSSELine("nic", "data: not-json", onKill, sent)
	handleSSELine("nic",
		`data: {"type":"killed","weapon":"5.56mm rifle","distance":-1,"killed":{"name":"A","unit_type":"mech","is_player":true},"by":{"name":"B","unit_type":"mech","is_player":false}}`,
		onKill, sent)
	handleSSELine("nic",
		`data: {"type":"killed","weapon":"5.56mm rifle","distance":-1,"killed":{"name":"AI","unit_type":"mech","is_player":false},"by":{"name":"P","unit_type":"mech","is_player":true}}`,
		onKill, sent)

	if len(events) != 1 {
		t.Fatalf("got %d callbacks, want 1", len(events))
	}
	if events[0].Weapon != "5.56mm rifle" {
		t.Fatalf("weapon = %q", events[0].Weapon)
	}
	if events[0].Killed == nil || events[0].Killed.Name != "A" {
		t.Fatalf("unexpected killed unit: %+v", events[0].Killed)
	}
	if !strings.Contains(raws[0], `"is_player":true`) {
		t.Fatalf("raw payload = %q", raws[0])
	}
}

func TestRunStreamDeliversPlayerKill(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Error("response writer does not support flushing")
			return
		}
		fmt.Fprintln(w, ": mech kills")
		fmt.Fprintln(w, ": tick 3")
		fmt.Fprintln(w,
			`data: {"type":"killed","weapon":"rpg launcher","distance":-1,"killed":{"name":"A","unit_type":"mech","is_player":true},"by":{"name":"B","unit_type":"mech","is_player":false}}`)
		flusher.Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	got := make(chan *Event, 1)
	done := make(chan struct{})

	go func() {
		defer close(done)
		RunStream(ctx, Stream{Name: "test", URL: srv.URL, VerifyTLS: true},
			func(name, raw string, ev *Event) { got <- ev },
			func() int64 { return 0 })
	}()

	select {
	case ev := <-got:
		if ev.Killed == nil || ev.Killed.Name != "A" {
			t.Fatalf("unexpected event: %+v", ev)
		}
	case <-time.After(3 * time.Second):
		cancel()
		t.Fatal("timed out waiting for kill event")
	}

	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("RunStream did not stop after cancel")
	}
}

func TestRunStreamBadStreamDoesNotBlockOthers(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	badURL := bad.URL
	bad.Close()

	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Error("response writer does not support flushing")
			return
		}
		fmt.Fprintln(w, ": mech kills")
		fmt.Fprintln(w,
			`data: {"type":"killed","weapon":"rpg launcher","distance":-1,"killed":{"name":"A","unit_type":"mech","is_player":true},"by":{"name":"B","unit_type":"mech","is_player":false}}`)
		flusher.Flush()
		<-r.Context().Done()
	}))
	defer good.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	got := make(chan *Event, 1)
	badDone := make(chan struct{})
	goodDone := make(chan struct{})

	go func() {
		defer close(badDone)
		RunStream(ctx, Stream{Name: "bad", URL: badURL, VerifyTLS: true},
			func(name, raw string, ev *Event) {
				t.Errorf("unexpected event from bad stream: %s", raw)
			},
			func() int64 { return 0 })
	}()

	go func() {
		defer close(goodDone)
		RunStream(ctx, Stream{Name: "good", URL: good.URL, VerifyTLS: true},
			func(name, raw string, ev *Event) { got <- ev },
			func() int64 { return 0 })
	}()

	select {
	case ev := <-got:
		if ev.Killed == nil || ev.Killed.Name != "A" {
			t.Fatalf("unexpected event: %+v", ev)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for kill event from good stream")
	}

	cancel()
	for name, done := range map[string]chan struct{}{
		"bad":  badDone,
		"good": goodDone,
	} {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatalf("RunStream(%s) did not stop after cancel", name)
		}
	}
}
