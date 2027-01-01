package randomizer

import (
	"hunt-showdown/tools"
	"hunt-showdown/weapons"
	"math/rand"
	"slices"
)

type TagMatch func(tags, gunTags []weapons.GunTag) bool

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

func HasAtLeastOne(tags, gunTags []weapons.GunTag) bool {
	for _, t := range tags {
		if slices.Contains(gunTags, t) {
			return true
		}
	}
	return false
}

func HasAll(tags, gunTags []weapons.GunTag) bool {
	for _, tag := range tags {
		found := slices.Contains(gunTags, tag)
		if !found {
			return false
		}
	}
	return true
}
