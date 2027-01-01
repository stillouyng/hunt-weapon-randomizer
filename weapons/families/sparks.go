package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewSparksFamily())
}

func NewSparksFamily() []weapons.Gun {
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

	return []weapons.Gun{
		{
			ID:     "sparks",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "sparks_pistol",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  1,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "sparks_pistol_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  2,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "sparks_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Silencer},
		},
		{
			ID:     "sparks_sniper",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Scope200m},
		},
		{
			ID:     "sparks_pistol_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  1,
			Tags:   []weapons.GunTag{weapons.Silencer},
		},
		{
			ID:     "sparks_pistol_silencer_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  2,
			Tags:   []weapons.GunTag{weapons.Silencer},
		},
	}
}
