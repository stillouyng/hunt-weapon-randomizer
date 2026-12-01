package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewCentennialFamily())
}

func NewCentennialFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoPoison,
				weapons.AmmoSubsonic,
			},
		},
	}

	return weapons.GunFamily{
		ID: "centennial",
		Variants: []weapons.Gun{
			{
				ID:    "centennial",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "centennial_shorty",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "centennial_sniper",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "centennial_shorty_silencer",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "centennial_trauma",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "centennial_pointman",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
