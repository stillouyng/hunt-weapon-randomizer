package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMartiniHenryFamily())
}

func NewMartiniHenryFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLong,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoIncendiary,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "martini_henry",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "martini_henry"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "martini_henry_deadeye",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "martini_henry"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeNormal, weapons.TypeSniper},
		},
		{
			ID:     "martini_henry_riposte",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "martini_henry"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
		{
			ID:     "martini_henry_marksman",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "martini_henry"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeSniper},
		},
		{
			ID:     "martini_henry_ironside",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "martini_henry"},
			Slots:  4,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
	}
}
