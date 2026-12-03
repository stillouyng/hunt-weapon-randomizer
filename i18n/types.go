package i18n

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

type AmmoNames struct {
	Class map[string]string `json:"class"`
	Type  map[string]string `json:"type"`
}

type WeaponsLocale struct {
	Families map[string]string `json:"families"`
	Guns     map[string]string `json:"guns"`
	Ammo     AmmoNames         `json:"ammo"`
}

type Locale struct {
	Name    string
	Emoji   string
	UI      map[string]string `json:"ui"`
	Weapons WeaponsLocale
}

type Translator struct {
	locales map[string]Locale
	def     string
}
