package randomizer

import (
	"hunt-showdown/weapons"
)

func FilterByAvailableSlots(c weapons.WeaponCatalog, maxSlots int) weapons.WeaponCatalog {
	available := make([]weapons.Gun, 0, len(c.Guns))
	for _, gun := range c.Guns {
		if gun.Slots <= maxSlots {
			available = append(available, gun)
		}
	}

	return weapons.WeaponCatalog{
		Guns: available,
	}
}
