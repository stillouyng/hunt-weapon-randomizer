package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewPaxFamily())
}

func NewPaxFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoFMJ,
				weapons.AmmoHighVelocity,
				weapons.AmmoIncendiary,
				weapons.AmmoPoison,
			},
		},
	}

	return weapons.GunFamily{
		ID: "pax",
		Variants: []weapons.Gun{
			{
				ID:    "pax",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "pax_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "pax_claw",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "pax_claw_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "pax_trueshot",
				Ammo:  ammoGroup,
				Slots: 1,
			},
			{
				ID:    "pax_trueshot_(dual)",
				Ammo:  ammoGroup,
				Slots: 2,
			},
		},
	}
}
