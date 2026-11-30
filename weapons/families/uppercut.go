package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewUppercutFamily())
}

func NewUppercutFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLong,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoIncendiary,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Uppercut",
		Variants: []weapons.Gun{
			{
				Name:  "Uppercut",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Uppercut (Dual)",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Uppercut Precision",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Uppercut Deadeye",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
