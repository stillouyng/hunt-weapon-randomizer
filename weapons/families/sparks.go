package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewSparksFamily())
}

func NewSparksFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLong,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoIncendiary,
				weapons.AmmoPoison,
				weapons.AmmoSubsonic,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Sparks",
		Variants: []weapons.Gun{
			{
				Name:  "Sparks",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Sparks Pistol",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Sparks Pistol (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Sparks Silencer",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Sparks Sniper",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Sparks Pistol Silencer",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Sparks Pistol Silencer (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
