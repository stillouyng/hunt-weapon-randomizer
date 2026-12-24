package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewBornheimFamily())
}

func NewBornheimFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoHighVelocity,
				weapons.AmmoSubsonic,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "bornheim_no3",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "bornheim_no3"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "bornheim_no3_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "bornheim_no3"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "bornheim_no3_match",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "bornheim_no3"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "bornheim_no3_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "bornheim_no3"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeSilencer},
		},
		{
			ID:     "bornheim_no3_silencer_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "bornheim_no3"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeSilencer},
		},
		{
			ID:     "bornheim_no3_extended",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "bornheim_no3"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "bornheim_no3_extended_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "bornheim_no3"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
	}
}
