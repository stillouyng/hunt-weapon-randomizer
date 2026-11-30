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
		Name: "Auto-5",
		Variants: []weapons.Gun{
			{
				Name:  "Auto-5",
				Ammo:  ammoGroup,
				Slots: 5,
			},
			{
				Name:  "Auto-4",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
