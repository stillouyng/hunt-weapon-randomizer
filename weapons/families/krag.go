package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewKragFamily())
}

func NewKragFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLongSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoIncendiary,
				weapons.AmmoSubsonic,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "krag",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "krag"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "krag_bayonet",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "krag"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "krag_sniper",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "krag"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Scope200m},
		},
		{
			ID:     "krag_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "krag"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Silencer},
		},
	}
}
