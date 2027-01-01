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
			Tags:   []weapons.GunTag{weapons.Melee},
		},
		{
			ID:     "katana",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  2,
			Tags:   []weapons.GunTag{weapons.Melee},
		},
		{
			ID:     "railroad_hammer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  2,
			Tags:   []weapons.GunTag{weapons.Melee},
		},
		{
			ID:     "baseball_bat",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  1,
			Tags:   []weapons.GunTag{weapons.Melee},
		},
		{
			ID:     "cavalry_saber",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  1,
			Tags:   []weapons.GunTag{weapons.Melee},
		},
		{
			ID:     "machete",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "melee"},
			Slots:  1,
			Tags:   []weapons.GunTag{weapons.Melee},
		},
	}
}
