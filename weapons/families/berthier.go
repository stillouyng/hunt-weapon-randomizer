package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewBerthierFamily())
}

func NewBerthierFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLongSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoIncendiary,
				// weapons.AmmoSpitzer,
			},
		},
	}

	return weapons.GunFamily{
		Guns: []weapons.Gun{
			{
				ID:     "berthier_1892",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "berthier_1892"},
				Slots:  3,
			},
			{
				ID:     "berthier_1892_riposte",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "berthier_1892"},
				Slots:  3,
			},
			{
				ID:     "berthier_1892_deadeye",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "berthier_1892"},
				Slots:  3,
			},
			{
				ID:     "berthier_1992_marksman",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "berthier_1892"},
				Slots:  3,
			},
		},
	}
}
