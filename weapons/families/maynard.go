package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMaynardFamily())
}

func NewMaynardFamily() []weapons.Gun {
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

	return []weapons.Gun{
		{
			ID:     "maynard_sniper",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "maynard_sniper"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeSniper},
		},
		{
			ID:     "maynard_sniper_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "maynard_sniper"},
			Slots:  5,
			Meta:   []weapons.MetaType{weapons.TypeSniper, weapons.TypeSilencer},
		},
	}
}
