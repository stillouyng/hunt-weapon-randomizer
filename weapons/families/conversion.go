package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewConversionFamily())
}

func NewConversionFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
			},
		},
	}

	return weapons.GunFamily{
		Guns: []weapons.Gun{{
			ID:     "conversion",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "conversion"},
			Slots:  1,
		}, {
			ID:     "conversion_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "conversion"},
			Slots:  2,
		}, {
			ID:     "conversion_chain_pistol",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "conversion"},
			Slots:  1,
		},
			{
				ID:     "conversion_chain_pistol_dual",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "conversion"},
				Slots:  2,
			},
		},
	}
}
