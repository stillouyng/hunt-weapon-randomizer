package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMarathonFamily())
}

func NewMarathonFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoIncendiary,
				weapons.AmmoPoison,
			},
		},
	}
	return []weapons.Gun{
		{
			ID:     "marathon",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "marathon"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "marathon_swift",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "marathon"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
	}
}
