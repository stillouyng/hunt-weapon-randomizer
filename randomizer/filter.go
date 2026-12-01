package randomizer

import (
	"hunt-showdown/weapons"
)

func FilterByAvailableSlots(c weapons.WeaponCatalog, maxSlots int) weapons.WeaponCatalog {
	catalog := make([]weapons.GunFamily, 0, len(c.Families))
	for _, family := range c.Families {
		var available []weapons.Gun
		for _, gun := range family.Variants {
			if gun.Slots <= maxSlots {
				available = append(available, gun)
			}
		}
		if len(available) > 0 {
			catalog = append(catalog, weapons.GunFamily{
				ID:       family.ID,
				Variants: available,
			})
		}
	}
	return weapons.WeaponCatalog{
		Families: catalog,
	}
}
