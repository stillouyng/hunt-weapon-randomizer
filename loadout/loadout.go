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

func GenerateLoadout(cw weapons.WeaponCatalog, ct tools.ToolCatalog, cc consumables.ConsumableCatalog, config bot_types.UserGenerationConfig, logger *slog.Logger, rng *rand.Rand) Loadout {
	rnd := rng.Float32()
	if rnd > 0.9 {
		presets := CollectPresets(cw, config, rng)
		preset := presets.Presets[rng.Intn(len(presets.Presets))]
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
