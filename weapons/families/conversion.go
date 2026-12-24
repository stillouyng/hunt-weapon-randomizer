package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewConversionFamily())
}

func NewConversionFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "conversion",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "conversion"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "conversion_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "conversion"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "conversion_chain_pistol",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "conversion"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "conversion_chain_pistol_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "conversion"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
	}
}
