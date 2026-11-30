package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewRangerFamily())
}

func NewRangerFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoIncendiary,
				weapons.AmmoPoison,
				weapons.AmmoSubsonic,
			},
		},
	}
	return weapons.GunFamily{
		Name: "Ranger 73",
		Variants: []weapons.Gun{
			{
				Name:  "Ranger 73",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Ranger 73 Aperture",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Ranger 73 Talon",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Ranger 73 Swift",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
