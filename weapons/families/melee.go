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
		Name: "Melee",
		Variants: []weapons.Gun{
			{
				Name:  "Combat Axe",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Katana",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Railroad Hammer",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Baseball Bat",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Cavalry Saber",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Machete",
				Ammo:  ammoGroup,
				Slots: 1,
			},
		},
	}
}
