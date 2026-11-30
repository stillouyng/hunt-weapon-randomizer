package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewOfficerFamily())
}

func NewOfficerFamily() weapons.GunFamily {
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
		Name: "Officer",
		Variants: []weapons.Gun{
			{
				Name:  "Officer",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Officer (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Officer Brawler",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Officer Brawler (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Officer Carbine",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Officer Carbine Deadeye",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
