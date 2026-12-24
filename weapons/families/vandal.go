package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewVandalFamily())
}

func NewVandalFamily() []weapons.Gun {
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

	return []weapons.Gun{
		{
			ID:     "vandal_73c",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vandal_73c"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "vandal_73c_striker",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vandal_73c"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "vandal_73c_bullseye",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "vandal_73c"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeSniper},
		},
	}
}
