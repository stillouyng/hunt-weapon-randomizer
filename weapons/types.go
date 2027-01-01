package weapons

type AmmoGroup struct {
	Class AmmoClass
	Types []AmmoType
}

type Family struct {
	ID string
}

type GunTag string

const (
	Normal        GunTag = "normal"
	Silencer      GunTag = "silencer"
	Melee         GunTag = "melee"
	Shotgun       GunTag = "shotgun"
	Experimental  GunTag = "experimental"
	Scope50m      GunTag = "scope_50m"      // Dead Eye
	Scope100m     GunTag = "scope_100m"     // Marksman
	Scope200m     GunTag = "scope_200m"     // Sniper
	ScopeFlexible GunTag = "scope_flexible" // Aperture
)

type Gun struct {
	ID     string
	Ammo   []AmmoGroup
	Family Family
	Slots  int
	Tags   []GunTag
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
