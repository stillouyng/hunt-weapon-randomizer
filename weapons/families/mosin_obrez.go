package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMosinObrezFamily())
}

func NewMosinObrezFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLongSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoIncendiary,
				// weapons.AmmoSpitzer,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "mosin_obrez",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "mosin_obrez"},
			Slots:  2,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "mosin_obrez_mace",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "mosin_obrez"},
			Slots:  2,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "mosin_obrez_extended",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "mosin_obrez"},
			Slots:  2,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "mosin_obrez_match",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "mosin_obrez"},
			Slots:  3,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "mosin_obrez_sharpeye",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "mosin_obrez"},
			Slots:  3,
			Tags:   []weapons.GunTag{weapons.Scope50m},
		},
	}
}
