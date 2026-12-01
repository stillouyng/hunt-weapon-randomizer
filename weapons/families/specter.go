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
		ID: "specter_1882",
		Variants: []weapons.Gun{
			{
				ID:    "specter_1882",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "specter_1882_shorty",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "specter_1882_bayonet",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
