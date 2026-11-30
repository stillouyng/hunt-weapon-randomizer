package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewTerminusFamily())
}

func NewTerminusFamily() weapons.GunFamily {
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
		Name: "Terminus",
		Variants: []weapons.Gun{
			{
				Name:  "Terminus",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Terminus Shorty",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
