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
		ID: "terminus",
		Variants: []weapons.Gun{
			{
				ID:    "terminus",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "terminus_shorty",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
