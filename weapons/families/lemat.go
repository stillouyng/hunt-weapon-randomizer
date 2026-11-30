package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewLeMatFamily())
}

func NewLeMatFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoIncendiary,
			},
		},
		{
			Class: weapons.AmmoClassShell,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoDragonBreath,
				weapons.AmmoSlug,
				weapons.AmmoStarShell,
			},
		},
	}

	return weapons.GunFamily{
		Name: "LeMat",
		Variants: []weapons.Gun{
			{
				Name:  "LeMat",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				Name:  "LeMat (Dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "LeMat Carbine",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "LeMat Carbine Marksman",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
