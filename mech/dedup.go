package mech

import (
	"encoding/json"
	"sync"
	"time"
)

type fingerprint struct {
	Killed   *Unit    `json:"killed"`
	By       *Unit    `json:"by"`
	Weapon   string   `json:"weapon"`
	Distance *float64 `json:"distance"`
}

// Deduper suppresses duplicate kills within one stream for a time window.
// Streams are independent: the same kill text on two streams is not suppressed.
type Deduper struct {
	mu     sync.Mutex
	window time.Duration
	recent map[string]time.Time
	now    func() time.Time
}

// NewDeduper creates a deduper with the given window.
func NewDeduper(window time.Duration) *Deduper {
	return &Deduper{
		window: window,
		recent: make(map[string]time.Time),
		now:    time.Now,
	}
}

// IsDuplicate reports whether this event was already seen on this stream
// within the dedup window. It records unseen events.
func (d *Deduper) IsDuplicate(stream string, e *Event) bool {
	key := stream + "|" + eventFingerprint(e)

	d.mu.Lock()
	defer d.mu.Unlock()

	now := d.now()
	for k, ts := range d.recent {
		if now.Sub(ts) > d.window {
			delete(d.recent, k)
		}
	}
	if _, ok := d.recent[key]; ok {
		return true
	}
	d.recent[key] = now
	return false
}

func eventFingerprint(e *Event) string {
	fp := fingerprint{}
	if e != nil {
		fp = fingerprint{
			Killed:   e.Killed,
			By:       e.By,
			Weapon:   e.Weapon,
			Distance: e.Distance,
		}
	}
	b, err := json.Marshal(fp)
	if err != nil {
		return ""
	}
	return string(b)
}
