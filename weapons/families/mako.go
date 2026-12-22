package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewMakoFamily())
}

func NewMakoFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLong,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
			},
		},
	}

	return weapons.GunFamily{
		Guns: []weapons.Gun{{
			ID:     "mako_1895",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "mako_1895"},
			Slots:  4,
		}, {
			ID:     "mako_1895_claw",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "mako_1895"},
			Slots:  4,
		},
			{
				ID:     "mako_1895_aperture",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "mako_1895"},
				Slots:  4,
			},
		},
	}
}
