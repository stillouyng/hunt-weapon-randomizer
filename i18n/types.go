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

type LocalizedTool struct {
	Tool     string
	Category []string
}

type LocalizedConsumable struct {
	Consumable string
	Category   string
}

type LocalizedMeta struct {
	Type string
	Name string
}

type LocalizedLoadout struct {
	Primary     LocalizedGun
	Secondary   LocalizedGun
	Tools       []LocalizedTool
	Consumables []LocalizedConsumable
	Meta        LocalizedMeta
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

type ToolsLocale struct {
	Families map[string]string `json:"families"`
	Items    map[string]string `json:"items"`
}

type ConsumablesLocale struct {
	Categories map[string]string `json:"categories"`
	Items      map[string]string `json:"items"`
}

type Locale struct {
	Name        string
	Emoji       string
	UI          map[string]string `json:"ui"`
	Presets     map[string]string `json:"presets"`
	Weapons     WeaponsLocale
	Tools       ToolsLocale
	Consumables ConsumablesLocale
}

type Translator struct {
	locales map[string]Locale
	def     string
}
