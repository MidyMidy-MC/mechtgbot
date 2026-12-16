package mech

import (
	"strings"
	"testing"
)

func floatPtr(v float64) *float64 { return &v }

func TestRenderPlayerKilledByAI(t *testing.T) {
	r := NewRenderer(nil, nil, []string{"嘲讽"})
	ev := &Event{
		Type:     "killed",
		Weapon:   "105mm smoothbore",
		Distance: floatPtr(3130.1),
		Killed:   &Unit{Name: "Tony", UnitType: "mech", IsPlayer: true},
		By:       &Unit{Name: "Asakura", UnitType: "mech", IsPlayer: false},
	}

	want := "Oops！Tony(机甲)被Asakura(机甲·AI)用105mm 滑膛炮在3130.1m外击杀了……嘲讽"
	if got := r.Render(ev); got != want {
		t.Fatalf("Render() = %q, want %q", got, want)
	}
}

func TestRenderUnknownWeaponFallsBack(t *testing.T) {
	r := NewRenderer(nil, nil, []string{"嘲讽"})
	ev := &Event{
		Weapon: "laser cannon",
		Killed: &Unit{Name: "Tony", UnitType: "mech", IsPlayer: true},
		By:     &Unit{Name: "Bob", UnitType: "mech", IsPlayer: true},
	}

	got := r.Render(ev)
	if !strings.Contains(got, "用laser cannon击杀了……") {
		t.Fatalf("Render() = %q, want original weapon preserved", got)
	}
}

func TestRenderOmitsNegativeOrMissingDistance(t *testing.T) {
	r := NewRenderer(nil, nil, []string{"嘲讽"})
	base := Event{
		Weapon: "5.56mm rifle",
		Killed: &Unit{Name: "Tony", UnitType: "mech", IsPlayer: true},
		By:     &Unit{Name: "Bob", UnitType: "mech", IsPlayer: true},
	}

	for name, dist := range map[string]*float64{
		"missing": nil,
		"minus1":  floatPtr(-1),
	} {
		ev := base
		ev.Distance = dist
		got := r.Render(&ev)
		if strings.Contains(got, "m外") {
			t.Fatalf("%s: Render() = %q, should not include distance", name, got)
		}
	}
}

func TestRenderUnnamedAIUnit(t *testing.T) {
	r := NewRenderer(nil, nil, []string{"嘲讽"})
	ev := &Event{
		Weapon: "rpg launcher",
		Killed: &Unit{Name: "", UnitType: "at_rifleman", IsPlayer: false},
		By:     &Unit{Name: "Bot", UnitType: "mech", IsPlayer: false},
	}

	got := r.Render(ev)
	if !strings.Contains(got, "Oops！反坦克兵·AI被Bot(机甲·AI)用RPG 火箭筒击杀了……") {
		t.Fatalf("Render() = %q", got)
	}
}

func TestRenderUppercasePlayerNameNotSwallowed(t *testing.T) {
	r := NewRenderer(nil, nil, []string{"嘲讽"})
	ev := &Event{
		Weapon: "empty",
		Killed: &Unit{Name: "PILOT-6", UnitType: "mech", IsPlayer: true},
		By:     &Unit{Name: "TONY", UnitType: "mech", IsPlayer: true},
	}

	got := r.Render(ev)
	if !strings.Contains(got, "PILOT-6(机甲)被TONY(机甲)用无武器击杀了……") {
		t.Fatalf("Render() = %q", got)
	}
}

func TestRendererOverrideMaps(t *testing.T) {
	r := NewRenderer(
		map[string]string{"mech": "战斗机甲"},
		map[string]string{"105mm smoothbore": "105炮"},
		[]string{"嘲讽"},
	)
	ev := &Event{
		Weapon: "105mm smoothbore",
		Killed: &Unit{Name: "Tony", UnitType: "mech", IsPlayer: true},
		By:     &Unit{Name: "Bob", UnitType: "tank", IsPlayer: true},
	}

	got := r.Render(ev)
	if !strings.Contains(got, "Tony(战斗机甲)被Bob(tank)用105炮击杀了……") {
		t.Fatalf("Render() = %q", got)
	}
}
