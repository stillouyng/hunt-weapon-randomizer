package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMosinNagantFamily())
}

func NewMosinNagantFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLongSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoIncendiary,
				// weapons.AmmoSpitzer,
			},
		},
	}

	return weapons.GunFamily{
		ID: "mosin_nagant",
		Variants: []weapons.Gun{
			{
				ID:    "mosin_nagant",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "mosin_nagant_bayonet",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "mosin_nagant_sniper",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "mosin_nagant_avtomat",
				Ammo:  ammoGroup,
				Slots: 5,
			},
		},
	}
}
