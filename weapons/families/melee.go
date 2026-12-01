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
		ID: "melee",
		Variants: []weapons.Gun{
			{
				ID:    "combat_axe",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "katana",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "railroad_hammer",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "baseball_bat",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "cavalry_saber",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "machete",
				Ammo:  ammoGroup,
				Slots: 1,
			},
		},
	}
}
