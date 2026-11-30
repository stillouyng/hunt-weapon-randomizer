package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewSlateFamily())
}

func NewSlateFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassShell,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoPennyShot,
				weapons.AmmoSlug,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Slate",
		Variants: []weapons.Gun{
			{
				Name:  "Slate",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Slate Riposte",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
