package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(New1890Family())
}

func New1890Family() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLong,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "1890_cavalry",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "1890_cavalry"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
	}
}
