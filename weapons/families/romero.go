package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewRomeroFamily())
}

func NewRomeroFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassShell,
			Types: []weapons.AmmoType{
				weapons.AmmoDragonBreath,
				weapons.AmmoSlug,
				weapons.AmmoPennyShot,
				weapons.AmmoStarShell,
			},
		},
	}

	return weapons.GunFamily{
		Guns: []weapons.Gun{{
			ID:     "romero_77",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "romero_77"},
			Slots:  4,
		}, {
			ID:     "romero_77_alamo",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "romero_77"},
			Slots:  4,
		}, {
			ID:     "romero_77_shorty",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "romero_77"},
			Slots:  2,
		}, {
			ID:     "romero_77_hatchet",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "romero_77"},
			Slots:  2,
		},
			{
				ID:     "romero_77_talon",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "romero_77"},
				Slots:  4,
			},
		},
	}
}
