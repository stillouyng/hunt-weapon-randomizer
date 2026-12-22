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
		Guns: []weapons.Gun{
			{
				ID:     "bomb_launcher",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "bomb"},
				Slots:  2,
			},
			{
				ID:     "bomb_lance",
				Ammo:   ammoGroup,
				Family: weapons.Family{ID: "bomb"},
				Slots:  3,
			},
		},
	}
}
