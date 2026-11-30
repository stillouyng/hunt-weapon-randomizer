package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewNagantFamily())
}

func NewNagantFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoHighVelocity,
				weapons.AmmoPoison,
				weapons.AmmoSubsonic,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Nagant M1895",
		Variants: []weapons.Gun{
			{
				Name:  "Nagant M1895",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Nagant M1895 (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Nagant M1895 Precision",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Nagant M1895 Silencer",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Nagant M1895 Silencer (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Nagant M1895 Deadeye",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
