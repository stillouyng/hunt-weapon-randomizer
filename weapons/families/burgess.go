package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewBurgessFamily())
}

func NewBurgessFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassShell,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoDragonBreath,
				weapons.AmmoFlechette,
				weapons.AmmoPennyShot,
				weapons.AmmoSlug,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "burgess",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "burgess"},
			Slots:  3,
			Tags:   []weapons.GunTag{weapons.Shotgun},
		},
		{
			ID:     "burgess_bayonet",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "burgess"},
			Slots:  3,
			Tags:   []weapons.GunTag{weapons.Shotgun},
		},
		{
			ID:     "burgess_trauma",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "burgess"},
			Slots:  3,
			Tags:   []weapons.GunTag{weapons.Shotgun},
		},
	}
}
