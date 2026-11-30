package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewRivalFamily())
}

func NewRivalFamily() weapons.GunFamily {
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
		Name: "Rival 78",
		Variants: []weapons.Gun{
			{
				Name:  "Rival 78",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Rival 78 Shorty",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Rival 78 Trauma",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Rival 78 Mace",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
