package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMosinNagantFamily())
}

func NewMosinNagantFamily() weapons.GunFamily {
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
		Name: "Mosin-Nagant",
		Variants: []weapons.Gun{
			{
				Name:  "Mosin-Nagant",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Mosin-Nagant Bayonet",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Mosin-Nagant Sniper",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Mosin-Nagant Avtomat",
				Ammo:  ammoGroup,
				Slots: 5,
			},
		},
	}
}
