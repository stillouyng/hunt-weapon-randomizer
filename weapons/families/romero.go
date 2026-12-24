package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewRomeroFamily())
}

func NewRomeroFamily() []weapons.Gun {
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

	return []weapons.Gun{
		{
			ID:     "romero_77",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "romero_77"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeShotgun},
		},
		{
			ID:     "romero_77_alamo",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "romero_77"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeShotgun},
		},
		{
			ID:     "romero_77_shorty",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "romero_77"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeShotgun},
		},
		{
			ID:     "romero_77_hatchet",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "romero_77"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeShotgun},
		},
		{
			ID:     "romero_77_talon",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "romero_77"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeShotgun},
		},
	}
}
