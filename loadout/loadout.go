package loadout

import (
	"hunt-showdown/bot_types"
	"hunt-showdown/consumables"
	"hunt-showdown/randomizer"
	"hunt-showdown/tools"
	"hunt-showdown/weapons"
	"log/slog"
	"math/rand"
)

type Meta struct {
	Type string
	Name string
}

type Loadout struct {
	Weapons     weapons.Set
	Tools       tools.Set
	Consumables consumables.Set
	Meta        Meta
}

func SelectPreset(presets Presets, rng *rand.Rand) Loadout {
	var total float64

	for _, preset := range presets.Presets {
		total = total + preset.Chance
	}

	roll := rng.Float64() * total

	for _, preset := range presets.Presets {
		roll -= preset.Chance

		if roll <= 0 {
			return Loadout{
				Weapons:     preset.Loadout.Weapons,
				Tools:       preset.Loadout.Tools,
				Consumables: preset.Loadout.Consumables,
				Meta: Meta{
					Type: "preset",
					Name: preset.ID,
				},
			}
		}
	}

	// fallback
	return Loadout{
		Weapons:     presets.Presets[0].Loadout.Weapons,
		Tools:       presets.Presets[0].Loadout.Tools,
		Consumables: presets.Presets[0].Loadout.Consumables,
		Meta: Meta{
			Type: "preset",
			Name: presets.Presets[0].ID,
		},
	}
}

func GenerateLoadout(cw weapons.WeaponCatalog, ct tools.ToolCatalog, cc consumables.ConsumableCatalog, config bot_types.UserGenerationConfig, logger *slog.Logger, rng *rand.Rand) Loadout {
	rnd := rng.Float64()
	if rnd < 0.2 {
		presets := CollectPresets(cw, config, rng)
		return SelectPreset(presets, rng)
	}
	return Loadout{
		Weapons:     randomizer.GenerateWeaponSet(cw, config.Quartermaster, logger, rng),
		Tools:       randomizer.GenerateToolSet(ct, config.Knife, config.FirstAid, logger, rng),
		Consumables: randomizer.GenerateConsumableSet(cc, logger, rng),
		Meta: Meta{
			Type: "random",
			Name: "chaos",
		},
	}
}
