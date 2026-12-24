package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewDrillingFamily())
}

func NewDrillingFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
			},
		},
		{
			Class: weapons.AmmoClassShell,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFlechette,
				weapons.AmmoPennyShot,
				weapons.AmmoSlug,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "drilling",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "drilling"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "drilling_shorty",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "drilling"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "drilling_hatchet",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "drilling"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
	}
}
