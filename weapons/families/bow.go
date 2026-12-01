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
		ID: "hunting_bow",
		Variants: []weapons.Gun{
			{
				ID:    "hunting_bow",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
