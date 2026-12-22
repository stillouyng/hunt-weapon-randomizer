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
		Guns: []weapons.Gun{{
			ID:     "maynard_sniper",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "maynard_sniper"},
			Slots:  4,
		},
			{
				ID:     "maynard_sniper_silencer",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "maynard_sniper"},
				Slots:  5,
			},
		},
	}
}
