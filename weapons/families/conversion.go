package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewConversionFamily())
}

func NewConversionFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Conversion",
		Variants: []weapons.Gun{
			{
				Name:  "Conversion",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Conversion (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Conversion Chain Pistol",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Conversion Chain Pistol (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
