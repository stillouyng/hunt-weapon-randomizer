package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewFrontierFamily())
}

func NewFrontierFamily() weapons.GunFamily {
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
		Name: "Frontier 73C",
		Variants: []weapons.Gun{
			{
				Name:  "Frontier 73C",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Frontier 73C Silencer",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Frontier 73C Marksman",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
