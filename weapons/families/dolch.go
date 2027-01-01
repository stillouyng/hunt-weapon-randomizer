package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewDolchFamily())
}

func NewDolchFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "dolch_96",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "dolch_96"},
			Slots:  2,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "dolch_96_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "dolch_96"},
			Slots:  3,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "dolch_96_claw",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "dolch_96"},
			Slots:  2,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "dolch_96_claw_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "dolch_96"},
			Slots:  3,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "dolch_96_bullseye",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "dolch_96"},
			Slots:  2,
			Tags:   []weapons.GunTag{weapons.Scope50m},
		},
		{
			ID:     "dolch_96_bullseye_dual",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "dolch_96"},
			Slots:  3,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
		{
			ID:     "dolch_96_precision",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "dolch_96"},
			Slots:  3,
			Tags:   []weapons.GunTag{weapons.Normal},
		},
	}
}
