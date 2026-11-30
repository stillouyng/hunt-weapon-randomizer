package randomizer

import (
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

func RandomGunAmmo(g weapons.Gun, rng *rand.Rand) weapons.Ammunition {
	ammo := make([]weapons.AmmoSelection, 0, len(g.Ammo))

	for _, group := range g.Ammo {
		ammo = append(ammo, weapons.AmmoSelection{
			Class: group.Class,
			Type:  RandomAmmo(group, rng),
		})
	}

	return weapons.Ammunition{
		Ammo: ammo,
	}
}
