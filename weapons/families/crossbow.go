package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewCrossbowFamily())
}

func NewCrossbowFamily() weapons.GunFamily {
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

	return weapons.GunFamily{
		ID: "crossbow",
		Variants: []weapons.Gun{
			{
				ID:    "crossbow",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "crossbow_deadeye",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
