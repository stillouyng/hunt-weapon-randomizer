package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(New1890Family())
}

func New1890Family() weapons.GunFamily {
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

	return weapons.GunFamily{
		Name: "1890 Cavalry",
		Variants: []weapons.Gun{
			{
				Name:  "1890 Cavalry",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
