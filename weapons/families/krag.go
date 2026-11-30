package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewKragFamily())
}

func NewKragFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLongSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoIncendiary,
				weapons.AmmoSubsonic,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Krag",
		Variants: []weapons.Gun{
			{
				Name:  "Krag",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Krag Bayonet",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Krag Sniper",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Krag Silencer",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
