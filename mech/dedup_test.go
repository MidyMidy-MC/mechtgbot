package mech

import (
	"testing"
	"time"
)

func TestDeduperPerStreamAndWindow(t *testing.T) {
	d := NewDeduper(60 * time.Second)
	now := time.Unix(1000, 0)
	d.now = func() time.Time { return now }

	ev := &Event{
		Weapon:   "105mm smoothbore",
		Distance: floatPtr(100),
		Killed:   &Unit{Name: "A", UnitType: "mech", IsPlayer: true},
		By:       &Unit{Name: "B", UnitType: "mech", IsPlayer: false},
	}

	if d.IsDuplicate("nic", ev) {
		t.Fatal("first event on nic should not be duplicate")
	}
	if !d.IsDuplicate("nic", ev) {
		t.Fatal("repeated event on nic should be duplicate")
	}
	if d.IsDuplicate("SenseT", ev) {
		t.Fatal("same event on another stream must not be suppressed")
	}

	now = now.Add(61 * time.Second)
	if d.IsDuplicate("nic", ev) {
		t.Fatal("event should be accepted again after window expires")
	}
}

func TestDeduperDifferentPayloadNotDuplicate(t *testing.T) {
	d := NewDeduper(60 * time.Second)
	d.now = func() time.Time { return time.Unix(1000, 0) }

	ev1 := &Event{
		Weapon: "5.56mm rifle",
		Killed: &Unit{Name: "A", UnitType: "mech", IsPlayer: true},
		By:     &Unit{Name: "B", UnitType: "mech", IsPlayer: true},
	}
	ev2 := &Event{
		Weapon: "5.56mm rifle",
		Killed: &Unit{Name: "C", UnitType: "mech", IsPlayer: true},
		By:     &Unit{Name: "B", UnitType: "mech", IsPlayer: true},
	}

	if d.IsDuplicate("nic", ev1) {
		t.Fatal("first event should not be duplicate")
	}
	if d.IsDuplicate("nic", ev2) {
		t.Fatal("different payload should not be duplicate")
	}
}
