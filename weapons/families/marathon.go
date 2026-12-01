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
		ID: "marathon",
		Variants: []weapons.Gun{
			{
				ID:    "marathon",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "marathon_swift",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
