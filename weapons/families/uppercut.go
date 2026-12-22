package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewUppercutFamily())
}

func NewUppercutFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLong,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoIncendiary,
			},
		},
	}

	return weapons.GunFamily{
		Guns: []weapons.Gun{{
			ID:     "uppercut",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "uppercut"},
			Slots:  2,
		}, {
			ID:     "uppercut_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "uppercut"},
			Slots:  3,
		}, {
			ID:     "uppercut_precision",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "uppercut"},
			Slots:  3,
		},
			{
				ID:     "uppercut_deadeye",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "uppercut"},
				Slots:  3,
			},
		},
	}
}
