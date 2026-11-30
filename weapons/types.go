package weapons

type AmmoGroup struct {
	Class AmmoClass
	Types []AmmoType
}

type Gun struct {
	Name  string
	Ammo  []AmmoGroup
	Slots int
}

type GunFamily struct {
	Name     string
	Variants []Gun
}

type WeaponCatalog struct {
	Families []GunFamily
}

type AmmoSelection struct {
	Class AmmoClass
	Type  AmmoType
}

type Ammunition struct {
	Ammo []AmmoSelection
}

type GunSelection struct {
	Family     GunFamily
	Gun        Gun
	Ammunition Ammunition
}

type Loadout struct {
	Primary   GunSelection
	Secondary GunSelection
}
