package loadout

import (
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

func generateLoadout(cw weapons.WeaponCatalog, ct tools.ToolCatalog, cc consumables.ConsumableCatalog, logger *slog.Logger, rng *rand.Rand) Loadout {
	return Loadout{
		Weapons:     randomizer.GenerateWeaponSet(cw, logger, rng),
		Tools:       randomizer.GenerateToolSet(ct, logger, rng),
		Consumables: randomizer.GenerateConsumableSet(cc, logger, rng),
	}
}
