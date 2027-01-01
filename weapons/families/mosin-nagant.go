package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMosinNagantFamily())
}

func NewMosinNagantFamily() []weapons.Gun {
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
			ID:     "mosin_nagant",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "mosin_nagant"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "mosin_nagant_bayonet",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "mosin_nagant"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "mosin_nagant_sniper",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "mosin_nagant"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Scope200m},
		},
		{
			ID:     "mosin_nagant_avtomat",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "mosin_nagant"},
			Slots:  5,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
	}
}
