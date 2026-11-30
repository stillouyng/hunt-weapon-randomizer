package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewVandalFamily())
}

func NewVandalFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoIncendiary,
				weapons.AmmoPoison,
				weapons.AmmoSubsonic,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Vandal 73C",
		Variants: []weapons.Gun{
			{
				Name:  "Vandal 73C",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Vandal 73C Striker",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Vandal 73C Bullseye",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
