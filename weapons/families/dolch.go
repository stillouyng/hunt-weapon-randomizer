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
		Name: "Dolch 96",
		Variants: []weapons.Gun{
			{
				Name:  "Dolch 96",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Dolch 96 (Dual)",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Dolch 96 Claw",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Dolch 96 Claw (Dual)",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Dolch 96 Bullseye",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Dolch 96 Bullseye (Dual)",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Dolch 96 Precision",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
