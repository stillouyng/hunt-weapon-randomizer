package loadout

import (
	"hunt-showdown/randomizer"
	"hunt-showdown/weapons"
	"math/rand"
)

func generateGunSet(c weapons.WeaponCatalog, tags [][]weapons.GunTag, matches []randomizer.TagMatch, qm bool, rng *rand.Rand) weapons.Set {
	var slotsLeft int
	if qm {
		slotsLeft = 6
	} else {
		slotsLeft = 5
	}

	guns := make([]weapons.GunPick, 0, 2)
	for i := range 2 {
		gun := randomizer.RandomGunByTag(c, slotsLeft, tags[i], matches[i], rng)
		guns = append(guns, randomizer.ConvertGunToGunPick(gun, rng))
		slotsLeft = slotsLeft - gun.Slots
	}
	return weapons.Set{Guns: guns}
}
