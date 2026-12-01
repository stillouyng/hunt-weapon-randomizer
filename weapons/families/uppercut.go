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
		ID: "uppercut",
		Variants: []weapons.Gun{
			{
				ID:    "uppercut",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "uppercut_(dual)",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "uppercut_precision",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "uppercut_deadeye",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
