package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewNitroFamily())
}

func NewNitroFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				// weapons.AmmoExplosive,
				// weapons.AmmoShredder,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Nitro Express",
		Variants: []weapons.Gun{
			{
				Name:  "Nitro Express",
				Ammo:  ammoGroup,
				Slots: 5,
			},
		},
	}
}
