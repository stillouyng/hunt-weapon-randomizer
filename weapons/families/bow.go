package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewBowFamily())
}

func NewBowFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoConcertinaArrow,
				weapons.AmmoPoisonArrow,
				// weapons.AmmoFragArrow,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Hunting Bow",
		Variants: []weapons.Gun{
			{
				Name:  "Hunting Bow",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
