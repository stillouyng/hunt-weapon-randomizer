package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMeleeFamily())
}

func NewMeleeFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMelee,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
			},
		},
	}

	return weapons.GunFamily{
		Guns: []weapons.Gun{{
			ID:     "combat_axe",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  2,
		}, {
			ID:     "katana",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  2,
		}, {
			ID:     "railroad_hammer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  2,
		}, {
			ID:     "baseball_bat",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  1,
		}, {
			ID:     "cavalry_saber",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  1,
		},
			{
				ID:     "machete",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "melee"},
				Slots:  1,
			},
		},
	}
}
