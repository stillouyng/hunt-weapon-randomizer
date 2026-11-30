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
		Name: "New Army",
		Variants: []weapons.Gun{
			{
				Name:  "New Army",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "New Army (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "New Army Swift",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "New Army Swift (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
