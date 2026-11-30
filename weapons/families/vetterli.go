package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewVetterliFamily())
}

func NewVetterliFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoIncendiary,
				weapons.AmmoSubsonic,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Vetterli 71",
		Variants: []weapons.Gun{
			{
				Name:  "Vetterli 71",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Vetterli 71 Deadeye",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Vetterli 71 Marksman",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Vetterli 71 Bayonet",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Vetterli 71 Silencer",
				Ammo:  ammoGroup,
				Slots: 3,
			},
			{
				Name:  "Vetterli 71 Cyclone",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
