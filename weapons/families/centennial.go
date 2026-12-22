package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewCentennialFamily())
}

func NewCentennialFamily() weapons.GunFamily {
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

	return weapons.GunFamily{
		Guns: []weapons.Gun{
			{
				ID:     "centennial",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "centennial"},
				Slots:  4,
			}, {
				ID:     "centennial_shorty",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "centennial"},
				Slots:  2,
			}, {
				ID:     "centennial_sniper",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "centennial"},
				Slots:  4,
			}, {
				ID:     "centennial_shorty_silencer",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "centennial"},
				Slots:  2,
			}, {
				ID:     "centennial_trauma",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "centennial"},
				Slots:  4,
			},
			{
				ID:     "centennial_pointman",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "centennial"},
				Slots:  2,
			},
		},
	}
}
