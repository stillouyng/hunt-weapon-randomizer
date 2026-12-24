package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewAutoFamily())
}

func NewAutoFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassShell,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFlechette,
				weapons.AmmoPennyShot,
				weapons.AmmoSlug,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "auto_5",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "auto_5"},
			Slots:  5,
			Meta:   []weapons.MetaType{weapons.TypeShotgun},
		},
		{
			ID:     "auto_4",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "auto_5"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeShotgun},
		},
	}
}
