package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewFrontierFamily())
}

func NewFrontierFamily() []weapons.Gun {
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
			ID:     "frontier_73c",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "frontier_73c"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "frontier_73c_silencer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "frontier_73c"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeSilencer},
		},
		{
			ID:     "frontier_73c_marksman",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "frontier_73c"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeSniper},
		},
	}
}
