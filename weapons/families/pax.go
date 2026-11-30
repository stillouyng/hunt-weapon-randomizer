package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewPaxFamily())
}

func NewPaxFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoIncendiary,
				weapons.AmmoPoison,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Pax",
		Variants: []weapons.Gun{
			{
				Name:  "Pax",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Pax (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Pax Claw",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Pax Claw (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Pax Trueshot",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Pax Trueshot (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
