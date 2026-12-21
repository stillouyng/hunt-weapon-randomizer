package randomizer

import (
	"hunt-showdown/consumables"
	"hunt-showdown/tools"
	"hunt-showdown/weapons"
	"math/rand"
	"slices"
)

func sliceRemoveByElement(slice []tools.Item, elementID string) []tools.Item {
	for index, item := range slice {
		if item.ID == elementID {
			return append(slice[:index], slice[index+1:]...)
		}
	}
	return slice
}

func RandomFamily(c weapons.WeaponCatalog, rng *rand.Rand) weapons.GunFamily {
	return c.Families[rng.Intn(len(c.Families))]
}

func RandomWeaponType(f weapons.GunFamily, rng *rand.Rand) weapons.Gun {
	return f.Variants[rng.Intn(len(f.Variants))]
}

func RandomAmmo(g weapons.AmmoGroup, rng *rand.Rand) weapons.AmmoType {
	return g.Types[rng.Intn(len(g.Types))]
}

func RandomGunAmmo(g weapons.Gun, rng *rand.Rand) []weapons.AmmoPick {
	ammo := make([]weapons.AmmoPick, 0, len(g.Ammo))

	for _, group := range g.Ammo {
		ammo = append(ammo, weapons.AmmoPick{
			Class: group.Class,
			Type:  RandomAmmo(group, rng),
		})
	}

	return ammo
}

func RandomToolByMeta(t tools.ToolCatalog, rng *rand.Rand, metaID string) tools.ToolPick {
	var toolsItems []tools.Item
	for _, it := range t.Items {
		if it.Meta.Type == metaID {
			toolsItems = append(toolsItems, it)
		}
	}
	index := rng.Intn(len(toolsItems))
	var categories []string
	for _, cat := range toolsItems[index].Categories {
		categories = append(categories, cat.ID)
	}
	return tools.ToolPick{
		ID:         toolsItems[index].ID,
		Categories: categories,
	}
}

func RandomToolExcept(t tools.ToolCatalog, rng *rand.Rand, config exceptConfig) tools.ToolPick {
	var availableItems []tools.Item
	for _, it := range t.Items {
		if !slices.Contains(config.Meta, it.Meta.Type) {
			availableItems = append(availableItems, it)
		}
	}
	if config.Items != nil {
		for _, item := range config.Items {
			availableItems = sliceRemoveByElement(availableItems, item)
		}
	}
	index := rng.Intn(len(availableItems))
	categories := make([]string, 0, len(availableItems[index].Categories))
	for _, cat := range availableItems[index].Categories {
		categories = append(categories, cat.ID)
	}
	return tools.ToolPick{
		ID:         availableItems[index].ID,
		Categories: categories,
	}
}

func RandomConsumable(c consumables.ConsumableCatalog, rng *rand.Rand) consumables.ConsumablePick {
	index := rng.Intn(len(c.Items))
	return consumables.ConsumablePick{
		ID:       c.Items[index].ID,
		Category: c.Items[index].Category.ID,
	}
}
