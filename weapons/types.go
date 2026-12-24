package weapons

type AmmoGroup struct {
	Class AmmoClass
	Types []AmmoType
}

type Family struct {
	ID string
}

type MetaType string

const (
	TypeNormal   MetaType = "normal"
	TypeSilencer MetaType = "silencer"
	TypeSniper   MetaType = "sniper"
	TypeMelee    MetaType = "melee"
	TypeShotgun  MetaType = "shotgun"
)

type Gun struct {
	ID     string
	Ammo   []AmmoGroup
	Family Family
	Slots  int
	Meta   []MetaType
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
