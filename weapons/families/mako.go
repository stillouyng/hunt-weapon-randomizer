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
		ID: "mako_1895",
		Variants: []weapons.Gun{
			{
				ID:    "mako_1895",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "mako_1895_claw",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "mako_1895_aperture",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
