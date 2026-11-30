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
		Name: "Scottfield",
		Variants: []weapons.Gun{
			{
				Name:  "Scottfield",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Scottfield (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Scottfield Brawler",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Scottfield Brawler (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Scottfield Spitfire",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Scottfield Spitfire (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Scottfield Precision",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Scottfield Swift",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "Scottfield Swift (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
