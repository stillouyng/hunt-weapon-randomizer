package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewLebelFamily())
}

func NewLebelFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLongSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoIncendiary,
				// weapons.AmmoSpitzer,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Lebel 1886",
		Variants: []weapons.Gun{
			{
				Name:  "Lebel 1886",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Lebel 1886 Aperture",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Lebel 1886 Talon",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Lebel 1886 Marksman",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
