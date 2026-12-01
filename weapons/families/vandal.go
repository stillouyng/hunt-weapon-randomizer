package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewVandalFamily())
}

func NewVandalFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoIncendiary,
				weapons.AmmoPoison,
				weapons.AmmoSubsonic,
			},
		},
	}

	return weapons.GunFamily{
		ID: "vandal_73c",
		Variants: []weapons.Gun{
			{
				ID:    "vandal_73c",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "vandal_73c_striker",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "vandal_73c_bullseye",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
