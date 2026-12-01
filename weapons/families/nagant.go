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
		ID: "nagant_m1895",
		Variants: []weapons.Gun{
			{
				ID:    "nagant_m1895",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "nagant_m1895_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "nagant_m1895_precision",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "nagant_m1895_silencer",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "nagant_m1895_silencer_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "nagant_m1895_deadeye",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
