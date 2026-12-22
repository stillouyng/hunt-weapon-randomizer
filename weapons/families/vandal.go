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
		Guns: []weapons.Gun{{
			ID:     "vandal_73c",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vandal_73c"},
			Slots:  2,
		}, {
			ID:     "vandal_73c_striker",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vandal_73c"},
			Slots:  2,
		},
			{
				ID:     "vandal_73c_bullseye",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "vandal_73c"},
				Slots:  2,
			},
		},
	}
}
