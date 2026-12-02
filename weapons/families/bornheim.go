package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewBornheimFamily())
}

func NewBornheimFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoHighVelocity,
				weapons.AmmoSubsonic,
			},
		},
	}

	return weapons.GunFamily{
		ID: "bornheim_no3",
		Variants: []weapons.Gun{
			{
				ID:    "bornheim_no3",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "bornheim_no3_dual",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "bornheim_no3_match",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "bornheim_no3_silencer",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "bornheim_no3_silencer_dual",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "bornheim_no3_extended",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "bornheim_no3_extended_dual",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
