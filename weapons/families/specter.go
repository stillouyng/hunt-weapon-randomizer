package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewSpecterFamily())
}

func NewSpecterFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassShell,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoDragonBreath,
				weapons.AmmoFlechette,
				weapons.AmmoSlug,
			},
		},
	}

	return weapons.GunFamily{
		Guns: []weapons.Gun{{
			ID:     "specter_1882",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "specter_1882"},
			Slots:  4,
		}, {
			ID:     "specter_1882_shorty",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "specter_1882"},
			Slots:  2,
		},
			{
				ID:     "specter_1882_bayonet",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "specter_1882"},
				Slots:  4,
			},
		},
	}
}
