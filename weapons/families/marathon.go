package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMarathonFamily())
}

func NewMarathonFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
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
		Name: "Marathon",
		Variants: []weapons.Gun{
			{
				Name:  "Marathon",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Marathon Swift",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
