package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewBerthierFamily())
}

func NewBerthierFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassLongSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoIncendiary,
				// weapons.AmmoSpitzer,
			},
		},
	}

	return weapons.GunFamily{
		ID: "berthier_1892",
		Variants: []weapons.Gun{
			{
				ID:    "berthier_1892",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "berthier_1892_riposte",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "berthier_1892_deadeye",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				ID:    "berthier_1992_marksman",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
