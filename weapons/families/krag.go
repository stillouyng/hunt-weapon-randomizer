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
		ID: "krag",
		Variants: []weapons.Gun{
			{
				ID:    "krag",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "krag_bayonet",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "krag_sniper",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "krag_silencer",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
