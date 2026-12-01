package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewBombFamily())
}

func NewBombFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassSpecial,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoDragonBreathCharge,
				weapons.AmmoHarpoon,
				weapons.AmmoSteelBall,
				weapons.AmmoWaxedFragCharge,
			},
		},
	}

	return weapons.GunFamily{
		ID: "bomb",
		Variants: []weapons.Gun{
			{
				ID:    "bomb_launcher",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "bomb_lance",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
