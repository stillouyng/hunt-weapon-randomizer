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
		ID: "frontier_73c",
		Variants: []weapons.Gun{
			{
				ID:    "frontier_73c",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "frontier_73c_silencer",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "frontier_73c_marksman",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
