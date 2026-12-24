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
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "vetterli_71_deadeye",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vetterli_71"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "vetterli_71_marksman",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vetterli_71"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeSniper},
		},
		{
			ID:     "vetterli_71_bayonet",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vetterli_71"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "vetterli_71_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vetterli_71"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeSilencer},
		},
		{
			ID:     "vetterli_71_cyclone",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vetterli_71"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
	}
}
