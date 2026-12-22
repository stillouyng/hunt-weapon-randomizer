package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewLancasterFamily())
}

func NewLancasterFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoPoison,
			},
		},
	}

	return weapons.GunFamily{
		Guns: []weapons.Gun{{
			ID:     "lancaster",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "lancaster"},
			Slots:  1,
		}, {
			ID:     "lancaster_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "lancaster"},
			Slots:  2,
		}, {
			ID:     "lancaster_cleaver",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "lancaster"},
			Slots:  1,
		},
			{
				ID:     "lancaster_cleaver_dual",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "lancaster"},
				Slots:  2,
			},
		},
	}
}
