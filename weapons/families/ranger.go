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
		Guns: []weapons.Gun{{
			ID:     "ranger_73",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "ranger_73"},
			Slots:  4,
		}, {
			ID:     "ranger_73_aperture",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "ranger_73"},
			Slots:  4,
		}, {
			ID:     "ranger_73_talon",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "ranger_73"},
			Slots:  4,
		},
			{
				ID:     "ranger_73_swift",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "ranger_73"},
				Slots:  4,
			},
		},
	}
}
