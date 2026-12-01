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
		ID: "ranger_73",
		Variants: []weapons.Gun{
			{
				ID:    "ranger_73",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "ranger_73_aperture",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "ranger_73_talon",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "ranger_73_swift",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
