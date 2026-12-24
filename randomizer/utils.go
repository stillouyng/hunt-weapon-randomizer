package randomizer

import (
	"hunt-showdown/tools"
	"hunt-showdown/weapons"
	"math/rand"
)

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

func ConvertGunToGunPick(g weapons.Gun, rng *rand.Rand) weapons.GunPick {
	ammo := RandomGunAmmo(g, rng)
	return weapons.GunPick{
		FamilyID: g.Family.ID,
		GunID:    g.ID,
		Ammo:     ammo,
	}
}
