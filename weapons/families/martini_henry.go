package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMartiniHenryFamily())
}

func NewMartiniHenryFamily() weapons.GunFamily {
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

	return weapons.GunFamily{
		ID: "martini_henry",
		Variants: []weapons.Gun{
			{
				ID:    "martini_henry",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "martini_henry_deadeye",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "martini_henry_riposte",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "martini_henry_marksman",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "martini_henry_ironside",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
