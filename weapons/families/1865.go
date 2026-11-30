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
		Name: "1865 Carbine",
		Variants: []weapons.Gun{
			{
				Name:  "1865 Carbine",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "1865 Carbine Aperture",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "1865 Carbine Silencer",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
