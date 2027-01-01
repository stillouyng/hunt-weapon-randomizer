package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewChuKoNuFamily())
}

func NewChuKoNuFamily() []weapons.Gun {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				// weapons.AmmoExplosiveBolt,
				weapons.AmmoIncendiaryBolt,
			},
		},
	}

	return []weapons.Gun{
		{
			ID:     "chu_ko_nu",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "chu_ko_nu"},
			Slots:  2,
			Tags:   []weapons.GunTag{weapons.Experimental, weapons.Silencer},
		},
	}
}
