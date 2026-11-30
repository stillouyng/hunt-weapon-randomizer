package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewHaymakerFamily())
}

func NewHaymakerFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLong,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoPoison,
			},
		},
		{
			Class: weapons.AmmoClassShell,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoDragonBreath,
				weapons.AmmoSlug,
				weapons.AmmoStarShell,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Haymaker",
		Variants: []weapons.Gun{
			{
				Name:  "Haymaker",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
