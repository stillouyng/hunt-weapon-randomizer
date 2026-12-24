package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewCentennialFamily())
}

func NewCentennialFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoPoison,
				weapons.AmmoSubsonic,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "centennial",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "centennial"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "centennial_shorty",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "centennial"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "centennial_sniper",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "centennial"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeSniper},
		},
		{
			ID:     "centennial_shorty_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "centennial"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeSilencer},
		},
		{
			ID:     "centennial_trauma",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "centennial"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "centennial_pointman",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "centennial"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeSniper},
		},
	}
}
