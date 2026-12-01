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
		ID: "bornheim_no.3",
		Variants: []weapons.Gun{
			{
				ID:    "bornheim_no.3",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "bornheim_no.3_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "bornheim_no.3_match",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "bornheim_no.3_silencer",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "bornheim_no.3_silencer_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "bornheim_no.3_extended",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "bornheim_no.3_extended_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
