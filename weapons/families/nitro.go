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
		Guns: []weapons.Gun{
			{
				ID:     "nitro_express",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "nitro_express"},
				Slots:  5,
			},
		},
	}
}
