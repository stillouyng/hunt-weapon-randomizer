package weapons

type AmmoGroup struct {
	Class AmmoClass
	Types []AmmoType
}

type Family struct {
	ID string
}

type Gun struct {
	ID     string
	Ammo   []AmmoGroup
	Family Family
	Slots  int
}

type WeaponCatalog struct {
	Guns []Gun
}

type AmmoPick struct {
	Class AmmoClass
	Type  AmmoType
}

type GunPick struct {
	FamilyID string
	GunID    string
	Ammo     []AmmoPick
}

type Set struct {
	Guns []GunPick
}
