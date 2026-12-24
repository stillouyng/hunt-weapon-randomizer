package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewHaymakerFamily())
}

func NewHaymakerFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLong,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoPoison,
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

	return []weapons.Gun{
		{
			ID:     "haymaker",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "haymaker"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeNormal},
		},
	}
}
