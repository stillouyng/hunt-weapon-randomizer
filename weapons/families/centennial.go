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
		Name: "Centennial",
		Variants: []weapons.Gun{
			{
				Name:  "Centennial",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Centennial Shorty",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Centennial Sniper",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Centennial Shorty Silencer",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Centennial Trauma",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Centennial Pointman",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
