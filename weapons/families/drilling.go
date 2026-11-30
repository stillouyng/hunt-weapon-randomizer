package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewDrillingFamily())
}

func NewDrillingFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
			},
		},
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
		Name: "Drilling",
		Variants: []weapons.Gun{
			{
				Name:  "Drilling",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Drilling Shorty",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Drilling Hatchet",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
