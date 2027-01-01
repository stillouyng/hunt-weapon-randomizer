package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewSlateFamily())
}

func NewSlateFamily() []weapons.Gun {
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

	return []weapons.Gun{
		{
			ID:     "slate",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "slate"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Shotgun},
		},
		{
			ID:     "slate_riposte",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "slate"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Shotgun},
		},
	}
}
