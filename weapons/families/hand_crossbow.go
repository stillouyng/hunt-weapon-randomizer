package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewHandCrossbowFamily())
}

func NewHandCrossbowFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoChaosBolt,
				weapons.AmmoChokeBolt,
				weapons.AmmoDragonBolt,
				weapons.AmmoPoisonBolt,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Hand Crossbow",
		Variants: []weapons.Gun{
			{
				Name:  "Hand Crossbow",
				Ammo:  ammoGroup,
				Slots: 1,
			},
		},
	}
}
