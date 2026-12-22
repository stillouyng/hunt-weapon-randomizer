package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewSlateFamily())
}

func NewSlateFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassShell,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoPennyShot,
				weapons.AmmoSlug,
			},
		},
	}

	return weapons.GunFamily{
		Guns: []weapons.Gun{{
			ID:     "slate",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "slate"},
			Slots:  4,
		},
			{
				ID:     "slate_riposte",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "slate"},
				Slots:  4,
			},
		},
	}
}
