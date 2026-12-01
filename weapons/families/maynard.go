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
		ID: "maynard_sniper",
		Variants: []weapons.Gun{
			{
				ID:    "maynard_sniper",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "maynard_sniper_silencer",
				Ammo:  ammoGroup,
				Slots: 5,
			},
		},
	}
}
