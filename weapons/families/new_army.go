package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewNewArmyFamily())
}

func NewNewArmyFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
			},
		},
	}

	return weapons.GunFamily{
		Guns: []weapons.Gun{{
			ID:     "new_army",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "new_army"},
			Slots:  1,
		}, {
			ID:     "new_army_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "new_army"},
			Slots:  2,
		}, {
			ID:     "new_army_swift",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "new_army"},
			Slots:  1,
		},
			{
				ID:     "new_army_swift_dual",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "new_army"},
				Slots:  2,
			},
		},
	}
}
