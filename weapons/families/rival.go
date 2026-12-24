package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewRivalFamily())
}

func NewRivalFamily() []weapons.Gun {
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
			ID:     "rival_78",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "rival_78"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeShotgun},
		},
		{
			ID:     "rival_78_shorty",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "rival_78"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeShotgun},
		},
		{
			ID:     "rival_78_trauma",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "rival_78"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeShotgun},
		},
		{
			ID:     "rival_78_mace",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "rival_78"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeShotgun},
		},
	}
}
