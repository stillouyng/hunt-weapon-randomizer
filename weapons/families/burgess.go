package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewBurgessFamily())
}

func NewBurgessFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassShell,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoDragonBreath,
				weapons.AmmoFlechette,
				weapons.AmmoPennyShot,
				weapons.AmmoSlug,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Burgess",
		Variants: []weapons.Gun{
			{
				Name:  "Burgess",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Burgess Bayonet",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Burgess Trauma",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
