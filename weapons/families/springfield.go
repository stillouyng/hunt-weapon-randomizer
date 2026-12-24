package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewSpringfieldFamily())
}

func NewSpringfieldFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoHighVelocity,
				weapons.AmmoPoison,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "springfield_1866",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "springfield_1866"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "springfield_1866_marksman",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "springfield_1866"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeNormal, weapons.TypeSniper},
		},
		{
			ID:     "springfield_1866_shorty",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "springfield_1866"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "springfield_1866_striker",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "springfield_1866"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "springfield_1866_bullseye",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "springfield_1866"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal, weapons.TypeSniper},
		},
		{
			ID:     "springfield_1866_bayonet",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "springfield_1866"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
	}
}
