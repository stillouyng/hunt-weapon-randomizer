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
		Name: "Bomb",
		Variants: []weapons.Gun{
			{
				Name:  "Bomb Launcher",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Bomb Lance",
				Ammo:  ammoGroup,
				Slots: 3,
			},
		},
	}
}
