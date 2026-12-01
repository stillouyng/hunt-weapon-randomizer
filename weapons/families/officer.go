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
		ID: "officer",
		Variants: []weapons.Gun{
			{
				ID:    "officer",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "officer_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "officer_brawler",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "officer_brawler_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "officer_carbine",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "officer_carbine_deadeye",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
