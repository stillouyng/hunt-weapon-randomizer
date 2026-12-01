package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewInfantryFamily())
}

func NewInfantryFamily() weapons.GunFamily {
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
		ID: "infantry_73l",
		Variants: []weapons.Gun{
			{
				ID:    "infantry_73l",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "infantry_73l_bayonet",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "infantry_73l_sniper",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
