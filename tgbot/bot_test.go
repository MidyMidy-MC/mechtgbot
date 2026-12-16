package tgbot

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetMe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/botTOKEN/getMe" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true,"result":{"id":42,"is_bot":true,"first_name":"Mech","last_name":"Notifier","username":"mech_bot"}}`)
	}))
	defer srv.Close()

	b, err := New(Options{
		Token:    "TOKEN",
		ChatID:   -1,
		APIBase:  srv.URL,
		Retry:    1,
		Interval: time.Second,
	})
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	me, err := b.GetMe(context.Background())
	if err != nil {
		t.Fatalf("GetMe() error: %v", err)
	}
	if me.ID != 42 || !me.IsBot || me.FirstName != "Mech" || me.LastName != "Notifier" || me.Username != "mech_bot" {
		t.Fatalf("unexpected user: %+v", me)
	}
}

func TestGetMeError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"ok":false,"description":"Unauthorized"}`)
	}))
	defer srv.Close()

	b, err := New(Options{
		Token:    "TOKEN",
		ChatID:   -1,
		APIBase:  srv.URL,
		Retry:    1,
		Interval: time.Second,
	})
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	if _, err := b.GetMe(context.Background()); err == nil {
		t.Fatal("expected error from GetMe")
	}
}
