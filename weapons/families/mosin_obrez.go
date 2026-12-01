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
		ID: "mosin_obrez",
		Variants: []weapons.Gun{
			{
				ID:    "mosin_obrez",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "mosin_obrez_mace",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "mosin_obrez_extended",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "mosin_obrez_match",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "mosin_obrez_sharpeye",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
