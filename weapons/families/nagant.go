package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewNagantFamily())
}

func NewNagantFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoHighVelocity,
				weapons.AmmoPoison,
				weapons.AmmoSubsonic,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "nagant_m1895",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "nagant_m1895"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "nagant_m1895_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "nagant_m1895"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "nagant_m1895_precision",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "nagant_m1895"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "nagant_m1895_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "nagant_m1895"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeSilencer},
		},
		{
			ID:     "nagant_m1895_silencer_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "nagant_m1895"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeSilencer},
		},
		{
			ID:     "nagant_m1895_deadeye",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "nagant_m1895"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
	}
}
