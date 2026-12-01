package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewScottfieldFamily())
}

func NewScottfieldFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoIncendiary,
			},
		},
	}

	return weapons.GunFamily{
		ID: "scottfield",
		Variants: []weapons.Gun{
			{
				ID:    "scottfield",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "scottfield_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "scottfield_brawler",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "scottfield_brawler_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "scottfield_spitfire",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "scottfield_spitfire_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "scottfield_precision",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "scottfield_swift",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "scottfield_swift_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
