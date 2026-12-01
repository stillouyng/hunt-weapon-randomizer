package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewNewArmyFamily())
}

func NewNewArmyFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassCompact,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
			},
		},
	}

	return weapons.GunFamily{
		ID: "new_army",
		Variants: []weapons.Gun{
			{
				ID:    "new_army",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "new_army_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "new_army_swift",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "new_army_swift_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
