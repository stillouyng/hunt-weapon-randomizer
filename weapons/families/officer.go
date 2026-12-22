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
		Guns: []weapons.Gun{{
			ID:     "officer",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "officer"},
			Slots:  1,
		}, {
			ID:     "officer_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "officer"},
			Slots:  2,
		}, {
			ID:     "officer_brawler",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "officer"},
			Slots:  1,
		}, {
			ID:     "officer_brawler_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "officer"},
			Slots:  2,
		}, {
			ID:     "officer_carbine",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "officer"},
			Slots:  3,
		},
			{
				ID:     "officer_carbine_deadeye",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "officer"},
				Slots:  3,
			},
		},
	}
}
