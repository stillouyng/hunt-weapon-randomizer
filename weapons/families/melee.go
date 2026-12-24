package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMeleeFamily())
}

func NewMeleeFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMelee,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "combat_axe",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeMelee},
		},
		{
			ID:     "katana",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeMelee},
		},
		{
			ID:     "railroad_hammer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeMelee},
		},
		{
			ID:     "baseball_bat",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeMelee},
		},
		{
			ID:     "cavalry_saber",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeMelee},
		},
		{
			ID:     "machete",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  1,
			Meta:   []weapons.MetaType{weapons.TypeMelee},
		},
	}
}
