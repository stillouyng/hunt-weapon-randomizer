package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewPaxFamily())
}

func NewPaxFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoIncendiary,
				weapons.AmmoPoison,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "pax",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "pax"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "pax_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "pax"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "pax_claw",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "pax"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "pax_claw_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "pax"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "pax_trueshot",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "pax"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "pax_trueshot_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "pax"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
	}
}
