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

func RandomWeaponType(c weapons.WeaponCatalog, rng *rand.Rand) weapons.Gun {
	return c.Guns[rng.Intn(len(c.Guns))]
}

func RandomGunByTag(c weapons.WeaponCatalog, slotsLeft int, tags []weapons.GunTag, matchTag TagMatch, rng *rand.Rand) weapons.Gun {
	var filteredWeapons []weapons.Gun
	for _, g := range c.Guns {
		if matchTag(tags, g.Tags) && g.Slots <= slotsLeft {
			filteredWeapons = append(filteredWeapons, g)
		}
	}
	if len(filteredWeapons) == 0 {
		return weapons.Gun{}
	}
	return filteredWeapons[rng.Intn(len(filteredWeapons))]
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
