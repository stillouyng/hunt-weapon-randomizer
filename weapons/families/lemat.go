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
		Guns: []weapons.Gun{{
			ID:     "lemat",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "lemat"},
			Slots:  1,
		}, {
			ID:     "lemat_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "lemat"},
			Slots:  2,
		}, {
			ID:     "lemat_carbine",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "lemat"},
			Slots:  3,
		},
			{
				ID:     "lemat_carbine_marksman",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "lemat"},
				Slots:  3,
			},
		},
	}
}
