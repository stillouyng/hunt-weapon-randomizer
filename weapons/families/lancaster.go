package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewLancasterFamily())
}

func NewLancasterFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoPoison,
			},
		},
	}

	return weapons.GunFamily{
		ID: "lancaster",
		Variants: []weapons.Gun{
			{
				ID:    "lancaster",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "lancaster_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "lancaster_cleaver",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "lancaster_cleaver_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
