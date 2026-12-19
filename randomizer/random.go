package randomizer

import (
	"hunt-showdown/tools"
	"hunt-showdown/weapons"
	"math/rand"
)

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
