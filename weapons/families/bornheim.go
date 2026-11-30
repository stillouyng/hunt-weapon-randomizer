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
		Name: "Bornheim No.3",
		Variants: []weapons.Gun{
			{
				Name:  "Bornheim No.3",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Bornheim No.3 (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Bornheim No.3 Match",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Bornheim No.3 Silencer",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Bornheim No.3 Silencer (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Bornheim No.3 Extended",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Bornheim No.3 Extended (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
