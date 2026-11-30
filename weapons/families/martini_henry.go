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
		Name: "Martini-Henry",
		Variants: []weapons.Gun{
			{
				Name:  "Martini-Henry",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Martini-Henry Deadeye",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Martini-Henry Riposte",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Martini-Henry Marksman",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Martini-Henry Ironside",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
