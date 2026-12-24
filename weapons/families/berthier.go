package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewBerthierFamily())
}

func NewBerthierFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLongSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoIncendiary,
				// weapons.AmmoSpitzer,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "berthier_1892",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "berthier_1892"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "berthier_1892_riposte",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "berthier_1892"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "berthier_1892_deadeye",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "berthier_1892"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "berthier_1992_marksman",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "berthier_1892"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeSniper},
		},
	}
}
