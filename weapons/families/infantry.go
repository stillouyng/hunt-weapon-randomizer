package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewInfantryFamily())
}

func NewInfantryFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoIncendiary,
				weapons.AmmoPoison,
				weapons.AmmoSubsonic,
			},
		},
	}

	return weapons.GunFamily{
		Guns: []weapons.Gun{{
			ID:     "infantry_73l",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "infantry_73l"},
			Slots:  4,
		}, {
			ID:     "infantry_73l_bayonet",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "infantry_73l"},
			Slots:  4,
		},
			{
				ID:     "infantry_73l_sniper",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "infantry_73l"},
				Slots:  4,
			},
		},
	}
}
