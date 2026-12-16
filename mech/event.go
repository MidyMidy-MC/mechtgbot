package mech

// Event is one frame from the /events/kills SSE stream.
type Event struct {
	Type     string   `json:"type"`
	Weapon   string   `json:"weapon"`
	Distance *float64 `json:"distance"`
	Killed   *Unit    `json:"killed"`
	By       *Unit    `json:"by"`
}

// Unit is the actor referenced in a kill event.
type Unit struct {
	Name     string `json:"name"`
	UnitType string `json:"unit_type"`
	IsPlayer bool   `json:"is_player"`
}

// KilledIsPlayer reports whether the killed side is a player.
func (e *Event) KilledIsPlayer() bool {
	return e != nil && e.Killed != nil && e.Killed.IsPlayer
}
