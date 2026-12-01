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
		ID: "sparks",
		Variants: []weapons.Gun{
			{
				ID:    "sparks",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "sparks_pistol",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "sparks_pistol_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "sparks_silencer",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "sparks_sniper",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "sparks_pistol_silencer",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "sparks_pistol_silencer_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
