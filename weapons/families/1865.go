package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(New1865Family())
}

func New1865Family() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoSubsonic,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "1865_carbine",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "1865_carbine"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "1865_carbine_aperture",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "1865_carbine"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeSniper, weapons.TypeNormal},
		},
		{
			ID:     "1865_carbine_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "1865_carbine"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeSilencer},
		},
	}
}
