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
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "krag_bayonet",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "krag"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "krag_sniper",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "krag"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeSniper},
		},
		{
			ID:     "krag_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "krag"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeSilencer},
		},
	}
}
