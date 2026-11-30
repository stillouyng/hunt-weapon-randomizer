package families

import "hunt-showdown/weapons"

func init() {
	weapons.RegisterFamily(NewSpringfieldFamily())
}

func NewSpringfieldFamily() weapons.GunFamily {
	ammoGroup := []weapons.AmmoGroup{
		{
			Class: weapons.AmmoClassMedium,
			Types: []weapons.AmmoType{
				weapons.AmmoRegular,
				weapons.AmmoHighVelocity,
				weapons.AmmoPoison,
			},
		},
	}

	return weapons.GunFamily{
		Name: "Springfield 1866",
		Variants: []weapons.Gun{
			{
				Name:  "Springfield 1866",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Springfield 1866 Marksman",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				Name:  "Springfield 1866 Shorty",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Springfield 1866 Striker",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Springfield 1866 Bullseye",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				Name:  "Springfield 1866 Bayonet",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
