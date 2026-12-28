package loadout

import (
	"hunt-showdown/randomizer"
	"hunt-showdown/weapons"
	"math/rand"
)

func generateGunSet(c weapons.WeaponCatalog, primaryMeta weapons.MetaType, secondaryMeta weapons.MetaType, qm bool, rng *rand.Rand) weapons.Set {
	var slotsLeft int
	if qm {
		slotsLeft = 6
	} else {
		slotsLeft = 5
	}
	primary := randomizer.RandomGunByMeta(c, slotsLeft, primaryMeta, rng)
	slotsLeft = slotsLeft - primary.Slots
	secondary := randomizer.RandomGunByMeta(c, slotsLeft, secondaryMeta, rng)
	return weapons.Set{
		Guns: []weapons.GunPick{
			randomizer.ConvertGunToGunPick(primary, rng),
			randomizer.ConvertGunToGunPick(secondary, rng),
		},
	}
}
