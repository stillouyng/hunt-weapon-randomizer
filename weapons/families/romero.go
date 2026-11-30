package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewRomeroFamily())
}

func NewRomeroFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassShell,
			Types: []weapons.AmmoType{
				weapons.AmmoDragonBreath,
				weapons.AmmoSlug,
				weapons.AmmoPennyShot,
				weapons.AmmoStarShell,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Romero 77",
		Variants: []weapons.Gun{
			{
				Name:  "Romero 77",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Romero 77 Alamo",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Romero 77 Shorty",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Romero 77 Hatchet",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Romero 77 Talon",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
