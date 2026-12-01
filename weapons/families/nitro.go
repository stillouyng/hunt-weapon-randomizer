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
		ID: "nitro_express",
		Variants: []weapons.Gun{
			{
				ID:    "nitro_express",
				Ammo:  ammoGroup,
				Slots: 5,
			},
		},
	}
}
