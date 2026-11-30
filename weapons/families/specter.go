package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewSpecterFamily())
}

func NewSpecterFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassShell,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoDragonBreath,
				weapons.AmmoFlechette,
				weapons.AmmoSlug,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Specter 1882",
		Variants: []weapons.Gun{
			{
				Name:  "Specter 1882",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Specter 1882 Shorty",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Specter 1882 Bayonet",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
