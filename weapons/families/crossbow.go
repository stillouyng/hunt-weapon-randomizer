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
		Name: "Crossbow",
		Variants: []weapons.Gun{
			{
				Name:  "Crossbow",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Crossbow Deadeye",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
