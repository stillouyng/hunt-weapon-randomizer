package localization

type AmmoNames struct {
	Class map[string]string `json:"class"`
	Type  map[string]string `json:"type"`
}

type Locale struct {
	Families map[string]string `json:"families"`
	Weapons  map[string]string `json:"weapons"`
	Ammo     AmmoNames         `json:"ammo"`
}

type Translator struct {
	locales map[string]Locale
	def     string
}
