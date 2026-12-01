package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewDolchFamily())
}

func NewDolchFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
			},
		},
	}

	return weapons.GunFamily{
		ID: "dolch_96",
		Variants: []weapons.Gun{
			{
				ID:    "dolch_96",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "dolch_96_(dual)",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "dolch_96_claw",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "dolch_96_claw_(dual)",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "dolch_96_bullseye",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "dolch_96_bullseye_(dual)",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "dolch_96_precision",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
