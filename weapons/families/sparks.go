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
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "sparks_pistol",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "sparks_pistol_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "sparks_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeSilencer},
		},
		{
			ID:     "sparks_sniper",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeSniper},
		},
		{
			ID:     "sparks_pistol_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeSilencer},
		},
		{
			ID:     "sparks_pistol_silencer_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "sparks"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeSilencer},
		},
	}
}
