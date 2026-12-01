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
		ID: "slate",
		Variants: []weapons.Gun{
			{
				ID:    "slate",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "slate_riposte",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
