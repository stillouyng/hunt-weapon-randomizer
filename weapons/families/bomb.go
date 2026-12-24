package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewBombFamily())
}

func NewBombFamily() []weapons.Gun {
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

	return []weapons.Gun{
		{
			ID:     "bomb_launcher",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "bomb"},
			Slots:  2,
			Meta:   []weapons.MetaType{weapons.TypeMelee},
		},
		{
			ID:     "bomb_lance",
			Ammo:   ammoGroup,
			Family: weapons.Family{ID: "bomb"},
			Slots:  3,
			Meta:   []weapons.MetaType{weapons.TypeMelee},
		},
	}
}
