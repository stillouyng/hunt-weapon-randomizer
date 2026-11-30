package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewInfantryFamily())
}

func NewInfantryFamily() weapons.GunFamily {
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
		Name: "Infantry 73L",
		Variants: []weapons.Gun{
			{
				Name:  "Infantry 73L",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Infantry 73L Bayonet",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Infantry 73L Sniper",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
