package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewTerminusFamily())
}

func NewTerminusFamily() weapons.GunFamily {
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
			ID:     "terminus",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "terminus"},
			Slots:  4,
		},
			{
				ID:     "terminus_shorty",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "terminus"},
				Slots:  2,
			},
		},
	}
}
