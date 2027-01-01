package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewLebelFamily())
}

func NewLebelFamily() []weapons.Gun {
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
			ID:     "lebel_1886",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "lebel_1886"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "lebel_1886_aperture",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "lebel_1886"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.ScopeFlexible},
		},
		{
			ID:     "lebel_1886_talon",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "lebel_1886"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "lebel_1886_marksman",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "lebel_1886"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Scope100m},
		},
	}
}
