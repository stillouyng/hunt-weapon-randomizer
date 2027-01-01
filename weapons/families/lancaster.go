package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewLancasterFamily())
}

func NewLancasterFamily() []weapons.Gun {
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

	return []weapons.Gun{
		{
			ID:     "lancaster",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "lancaster"},
			Slots:  1,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "lancaster_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "lancaster"},
			Slots:  2,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "lancaster_cleaver",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "lancaster"},
			Slots:  1,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "lancaster_cleaver_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "lancaster"},
			Slots:  2,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
	}
}
