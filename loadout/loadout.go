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

type Loadout struct {
	Weapons     weapons.Set
	Tools       tools.Set
	Consumables consumables.Set
}

func GenerateLoadout(cw weapons.WeaponCatalog, ct tools.ToolCatalog, cc consumables.ConsumableCatalog, config bot_types.UserGenerationConfig, logger *slog.Logger, rng *rand.Rand) Loadout {
	return Loadout{
		Weapons:     randomizer.GenerateWeaponSet(cw, config.Quartermaster, logger, rng),
		Tools:       randomizer.GenerateToolSet(ct, config.Knife, config.FirstAid, logger, rng),
		Consumables: randomizer.GenerateConsumableSet(cc, logger, rng),
	}
}
