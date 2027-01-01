package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewHandCrossbowFamily())
}

func NewHandCrossbowFamily() []weapons.Gun {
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

	return []weapons.Gun{
		{
			ID:     "hand_crossbow",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "hand_crossbow"},
			Slots:  1,
			Tags:   []weapons.GunTag{weapons.Experimental, weapons.Silencer},
		},
	}
}
