package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewScottfieldFamily())
}

func NewScottfieldFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoIncendiary,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "scottfield",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "scottfield"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "scottfield_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "scottfield"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "scottfield_brawler",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "scottfield"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "scottfield_brawler_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "scottfield"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "scottfield_spitfire",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "scottfield"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "scottfield_spitfire_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "scottfield"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "scottfield_precision",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "scottfield"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "scottfield_swift",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "scottfield"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "scottfield_swift_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "scottfield"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
	}
}
