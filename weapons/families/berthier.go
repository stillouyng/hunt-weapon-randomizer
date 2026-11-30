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
		Name: "Berthier 1892",
		Variants: []weapons.Gun{
			{
				Name:  "Berthier 1892",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Berthier 1892 Riposte",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Berthier 1892 Deadeye",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Berthier 1992 Marksman",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
