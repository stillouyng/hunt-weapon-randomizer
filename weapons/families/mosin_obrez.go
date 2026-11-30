package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMosinObrezFamily())
}

func NewMosinObrezFamily() weapons.GunFamily {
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
		Name: "Mosin Obrez",
		Variants: []weapons.Gun{
			{
				Name:  "Mosin Obrez",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Mosin Obrez Mace",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Mosin Obrez Extended",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Mosin Obrez Match",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Mosin Obrez Sharpeye",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
