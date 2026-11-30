package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMaynardFamily())
}

func NewMaynardFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoHighVelocity,
				weapons.AmmoSubsonic,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Maynard Sniper",
		Variants: []weapons.Gun{
			{
				Name:  "Maynard Sniper",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Maynard Sniper Silencer",
				Ammo:  ammoGroup,
				Slots: 5,
			},
		},
	}
}
