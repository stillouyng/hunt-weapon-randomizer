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
		ID: "lemat",
		Variants: []weapons.Gun{
			{
				ID:    "lemat",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "lemat_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "lemat_carbine",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "lemat_carbine_marksman",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
