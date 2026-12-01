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
		ID: "springfield_1866",
		Variants: []weapons.Gun{
			{
				ID:    "springfield_1866",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "springfield_1866_marksman",
				Ammo:  ammoGroup,
				Slots: 4,
			},
			{
				ID:    "springfield_1866_shorty",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "springfield_1866_striker",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "springfield_1866_bullseye",
				Ammo:  ammoGroup,
				Slots: 2,
			},
			{
				ID:    "springfield_1866_bayonet",
				Ammo:  ammoGroup,
				Slots: 4,
			},
		},
	}
}
