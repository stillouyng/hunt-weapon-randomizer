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
		Guns: []weapons.Gun{
			{
				ID:     "hunting_bow",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "hunting_bow"},
				Slots:  3,
			},
		},
	}
}
