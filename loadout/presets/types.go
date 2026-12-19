package presets

import "hunt-showdown/loadout"

type Preset struct {
	ID      string
	Chance  float64
	Loadout loadout.Loadout
}

type Presets struct {
	Presets []Preset
}
