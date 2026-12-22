package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewSparksFamily())
}

func NewSparksFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLong,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoIncendiary,
				weapons.AmmoPoison,
				weapons.AmmoSubsonic,
			},
		},
	}

	return weapons.GunFamily{
		Guns: []weapons.Gun{{
			ID:     "sparks",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  4,
		}, {
			ID:     "sparks_pistol",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  1,
		}, {
			ID:     "sparks_pistol_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  2,
		}, {
			ID:     "sparks_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  4,
		}, {
			ID:     "sparks_sniper",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  4,
		}, {
			ID:     "sparks_pistol_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  1,
		},
			{
				ID:     "sparks_pistol_silencer_dual",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "sparks"},
				Slots:  2,
			},
		},
	}
}
