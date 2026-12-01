package weapons

type AmmoGroup struct {
	Class AmmoClass
	Types []AmmoType
}

type Gun struct {
	ID    string
	Ammo  []AmmoGroup
	Slots int
}

type GunFamily struct {
	ID       string
	Variants []Gun
}

type WeaponCatalog struct {
	Families []GunFamily
}

// Randomizer
type AmmoPick struct {
	Class AmmoClass
	Type  AmmoType
}

type GunPick struct {
	FamilyID string
	GunID    string
	Ammo     []AmmoPick
}

type Loadout struct {
	Primary   GunPick
	Secondary GunPick
}

// Localization
type LocalizedAmmo struct {
	Class string
	Type  string
}

type LocalizedGun struct {
	Family string
	Gun    string
	Ammo   []LocalizedAmmo
}

type LocalizedLoadout struct {
	Primary   LocalizedGun
	Secondary LocalizedGun
}
