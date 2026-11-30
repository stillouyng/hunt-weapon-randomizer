package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewChuKoNuFamily())
}

func NewChuKoNuFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				// weapons.AmmoExplosiveBolt,
				weapons.AmmoIncendiaryBolt,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Chu Ko Nu",
		Variants: []weapons.Gun{
			{
				Name:  "Chu Ko Nu",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
