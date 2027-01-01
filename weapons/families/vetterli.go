package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewVetterliFamily())
}

func NewVetterliFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoIncendiary,
				weapons.AmmoSubsonic,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "vetterli_71",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vetterli_71"},
			Slots:  3,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "vetterli_71_deadeye",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vetterli_71"},
			Slots:  3,
			Tags:   []weapons.GunTag{weapons.Scope50m},
		},
		{
			ID:     "vetterli_71_marksman",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vetterli_71"},
			Slots:  3,
			Tags:   []weapons.GunTag{weapons.Scope100m},
		},
		{
			ID:     "vetterli_71_bayonet",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vetterli_71"},
			Slots:  3,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "vetterli_71_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vetterli_71"},
			Slots:  3,
			Tags:   []weapons.GunTag{weapons.Silencer},
		},
		{
			ID:     "vetterli_71_cyclone",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vetterli_71"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
	}
}
