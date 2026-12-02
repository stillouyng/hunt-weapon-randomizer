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

type Locale struct {
	Name     string
	Emoji    string
	UI       map[string]string `json:"ui"`
	Families map[string]string `json:"families"`
	Weapons  map[string]string `json:"weapons"`
	Ammo     AmmoNames         `json:"ammo"`
}

type Translator struct {
	locales map[string]Locale
	def     string
}
