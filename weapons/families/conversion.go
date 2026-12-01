package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewConversionFamily())
}

func NewConversionFamily() weapons.GunFamily {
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
		ID: "conversion",
		Variants: []weapons.Gun{
			{
				ID:    "conversion",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "conversion_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "conversion_chain_pistol",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "conversion_chain_pistol_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
