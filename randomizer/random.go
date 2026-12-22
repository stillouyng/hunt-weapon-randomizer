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

func RandomGunByMeta(c weapons.WeaponCatalog, slotsLeft int64, rng *rand.Rand) weapons.Gun {
	return weapons.Gun{}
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

func convertToolToToolPick(t tools.Item) tools.ToolPick {
	categories := make([]string, 0, len(t.Categories))
	for _, cat := range t.Categories {
		categories = append(categories, cat.ID)
	}
	return tools.ToolPick{
		ID:         t.ID,
		Categories: categories,
	}
}

func RandomTool(t tools.ToolCatalog, rng *rand.Rand) tools.ToolPick {
	index := rng.Intn(len(t.Items))
	return convertToolToToolPick(t.Items[index])
}

func RandomToolByMeta(t tools.ToolCatalog, rng *rand.Rand, metaID string) tools.ToolPick {
	var toolsItems []tools.Item
	for _, it := range t.Items {
		if it.Meta.Type == metaID {
			toolsItems = append(toolsItems, it)
		}
	}
	index := rng.Intn(len(toolsItems))
	return convertToolToToolPick(toolsItems[index])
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
	return convertToolToToolPick(availableItems[index])
}

func RandomConsumable(c consumables.ConsumableCatalog, rng *rand.Rand) consumables.ConsumablePick {
	index := rng.Intn(len(c.Items))
	return consumables.ConsumablePick{
		ID:       c.Items[index].ID,
		Category: c.Items[index].Category.ID,
	}
}
