package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewRivalFamily())
}

func NewRivalFamily() weapons.GunFamily {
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

	return weapons.GunFamily{
		Guns: []weapons.Gun{{
			ID:     "rival_78",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "rival_78"},
			Slots:  4,
		}, {
			ID:     "rival_78_shorty",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "rival_78"},
			Slots:  2,
		}, {
			ID:     "rival_78_trauma",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "rival_78"},
			Slots:  4,
		},
			{
				ID:     "rival_78_mace",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "rival_78"},
				Slots:  2,
			},
		},
	}
}
