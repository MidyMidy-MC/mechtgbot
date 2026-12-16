package mech

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"
)

var defaultUnits = map[string]string{
	"mech":         "机甲",
	"apc":          "装甲车",
	"command_base": "指挥部",
	"rifleman":     "步枪兵",
	"at_rifleman":  "反坦克兵",
	"civilian":     "平民",
	"bunker":       "碉堡",
}

// The contract only lists a subset, but production also emits entries such as
// "loitering munition". Unknown weapons must fall back to the original text.
var defaultWeapons = map[string]string{
	"30mm autocannon":     "30mm 机炮",
	"105mm smoothbore":    "105mm 滑膛炮",
	"unguided rocket pod": "无制导火箭巢",
	"he rocket pod":       "高爆火箭巢",
	"saclos atgm":         "SACLOS 反坦克导弹",
	"top-attack ir atgm":  "红外攻顶导弹",
	"rpg launcher":        "RPG 火箭筒",
	"12.7mm machine gun":  "12.7mm 机枪",
	"apc atgm":            "装甲车反坦克导弹",
	"5.56mm rifle":        "5.56mm 步枪",
	"empty":               "无武器",
	"loitering munition":  "巡飞弹",
}

var unnamedUnits = map[string]struct{}{
	"":             {},
	"apc":          {},
	"command_base": {},
	"mech":         {},
	"bunker":       {},
	"wreck":        {},
	"corpse":       {},
	"rifleman":     {},
	"at_rifleman":  {},
	"civilian":     {},
}

// Renderer renders kill events into Telegram messages.
type Renderer struct {
	units    map[string]string
	weapons  map[string]string
	sarcasms []string
	mu       sync.Mutex
	rng      *rand.Rand
}

// NewRenderer builds a renderer. Override maps are merged on top of the
// built-in defaults.
func NewRenderer(units, weapons map[string]string, sarcasms []string) *Renderer {
	u := copyMap(defaultUnits)
	mergeMap(u, units)
	w := copyMap(defaultWeapons)
	mergeMap(w, weapons)
	return &Renderer{
		units:    u,
		weapons:  w,
		sarcasms: append([]string(nil), sarcasms...),
		rng:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func copyMap(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func mergeMap(dst, src map[string]string) {
	for k, v := range src {
		key := strings.ToLower(strings.TrimSpace(k))
		if key == "" {
			continue
		}
		dst[key] = v
	}
}

// Sarcasm returns a random sarcasm line.
func (r *Renderer) Sarcasm() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.sarcasms) == 0 {
		return ""
	}
	return r.sarcasms[r.rng.Intn(len(r.sarcasms))]
}

func (r *Renderer) unitName(unitType string) string {
	key := strings.ToLower(unitType)
	if key == "" {
		return "未知"
	}
	if cn, ok := r.units[key]; ok {
		return cn
	}
	return key
}

func (r *Renderer) weaponName(weapon string) string {
	key := strings.ToLower(strings.TrimSpace(weapon))
	if cn, ok := r.weapons[key]; ok {
		return cn
	}
	if strings.TrimSpace(weapon) == "" {
		return "未知武器"
	}
	return weapon
}

func (r *Renderer) label(name, unitType string, isBot bool) string {
	cn := r.unitName(unitType)
	if isBot {
		cn += "·AI"
	}

	n := strings.TrimSpace(name)
	key := strings.ToLower(strings.ReplaceAll(n, " ", "_"))
	if key == "" || key == strings.ToLower(unitType) {
		return cn
	}
	if _, ok := unnamedUnits[key]; ok {
		return cn
	}
	return fmt.Sprintf("%s(%s)", n, cn)
}

// Render formats a kill event as a single message line.
func (r *Renderer) Render(e *Event) string {
	killed := &Unit{Name: "?"}
	by := &Unit{Name: "?"}
	weapon := ""
	var distance *float64

	if e != nil {
		if e.Killed != nil {
			killed = e.Killed
		}
		if e.By != nil {
			by = e.By
		}
		weapon = e.Weapon
		distance = e.Distance
	}

	ks := r.label(killed.Name, killed.UnitType, !killed.IsPlayer)
	bs := r.label(by.Name, by.UnitType, !by.IsPlayer)
	weaponText := r.weaponName(weapon)

	where := ""
	if distance != nil && *distance >= 0 {
		where = "在" + strconv.FormatFloat(*distance, 'f', -1, 64) + "m外"
	}

	return fmt.Sprintf("Oops！%s被%s用%s%s击杀了……%s",
		ks, bs, weaponText, where, r.Sarcasm())
}
