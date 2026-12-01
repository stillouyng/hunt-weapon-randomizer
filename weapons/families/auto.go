package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewAutoFamily())
}

func NewAutoFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassShell,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFlechette,
				weapons.AmmoPennyShot,
				weapons.AmmoSlug,
			},
		},
	}

	return weapons.GunFamily{
		ID: "auto_5",
		Variants: []weapons.Gun{
			{
				ID:    "auto_5",
				Ammo:  ammoGroup,
				Slots: 5,
			},
			{
				ID:    "auto_4",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
