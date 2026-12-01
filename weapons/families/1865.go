package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(New1865Family())
}

func New1865Family() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoSubsonic,
			},
		},
	}

	return weapons.GunFamily{
		ID: "1865_carbine",
		Variants: []weapons.Gun{
			{
				ID:    "1865_carbine",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "1865_carbine_aperture",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "1865_carbine_silencer",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
