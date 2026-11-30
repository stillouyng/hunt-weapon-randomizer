package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMakoFamily())
}

func NewMakoFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLong,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Mako 1895",
		Variants: []weapons.Gun{
			{
				Name:  "Mako 1895",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Mako 1895 Claw",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Mako 1895 Aperture",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
