package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewCrossbowFamily())
}

func NewCrossbowFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				// weapons.ExplosiveBolt,
				weapons.AmmoShotBolt,
				weapons.AmmoSteelBolt,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "crossbow",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "crossbow"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Experimental, weapons.Silencer},
		},
		{
			ID:     "crossbow_deadeye",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "crossbow"},
			Slots:  4,
			Tags:   []weapons.GunTag{weapons.Scope50m, weapons.Silencer},
		},
	}
}
