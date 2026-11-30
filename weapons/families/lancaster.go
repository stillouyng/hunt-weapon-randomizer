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
		Name: "Lancaster",
		Variants: []weapons.Gun{
			{
				Name:  "Lancaster",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Lancaster (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Lancaster Cleaver",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Lancaster Cleaver (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
