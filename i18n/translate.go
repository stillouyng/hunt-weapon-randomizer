package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"hunt-showdown/weapons"
	"io/fs"
	"path"
	"sort"
	"strings"
)

//go:embed locales/*.json
var localesFS embed.FS

func New(defaultLang string) (*Translator, error) {
	entries, err := fs.ReadDir(localesFS, "locales")
	if err != nil {
		return nil, err
	}

	t := &Translator{locales: make(map[string]Locale), def: defaultLang}
	for _, e := range entries {
		data, err := localesFS.ReadFile(path.Join("locales", e.Name()))
		if err != nil {
			return nil, err
		}
		var l Locale
		if err := json.Unmarshal(data, &l); err != nil {
			return nil, fmt.Errorf("parse %s: %w", e.Name(), err)
		}
		t.locales[strings.TrimSuffix(e.Name(), ".json")] = l
	}

	if _, ok := t.locales[defaultLang]; !ok {
		return nil, fmt.Errorf("default locale %q not found", defaultLang)
	}
	return t, nil
}

func (t *Translator) lookup(lang string, pick func(Locale) map[string]string, id string) string {
	if l, ok := t.locales[lang]; ok {
		if v, ok := pick(l)[id]; ok {
			return v
		}
	}
	if v, ok := pick(t.locales[t.def])[id]; ok {
		return v
	}
	return id
}

func (t *Translator) family(lang, id string) string {
	return t.lookup(lang, func(l Locale) map[string]string { return l.Weapons.Families }, id)
}

func (t *Translator) weapon(lang, id string) string {
	return t.lookup(lang, func(l Locale) map[string]string { return l.Weapons.Guns }, id)
}

func (t *Translator) ammoClass(lang, id string) string {
	return t.lookup(lang, func(l Locale) map[string]string { return l.Weapons.Ammo.Class }, id)
}

func (t *Translator) ammoType(lang, id string) string {
	return t.lookup(lang, func(l Locale) map[string]string { return l.Weapons.Ammo.Type }, id)
}

func (t *Translator) gun(lang string, g weapons.GunPick) LocalizedGun {
	out := LocalizedGun{
		Family: t.family(lang, g.FamilyID),
		Gun:    t.weapon(lang, g.GunID),
		Ammo:   make([]LocalizedAmmo, 0, len(g.Ammo)),
	}
	for _, a := range g.Ammo {
		out.Ammo = append(out.Ammo, LocalizedAmmo{
			Class: t.ammoClass(lang, string(a.Class)),
			Type:  t.ammoType(lang, string(a.Type)),
		})
	}
	return out
}

func (t *Translator) UI(lang, key string) string {
	return t.lookup(lang, func(l Locale) map[string]string { return l.UI }, key)
}

func (t *Translator) Translate(l weapons.Loadout, lang string) LocalizedLoadout {
	return LocalizedLoadout{
		Primary:   t.gun(lang, l.Primary),
		Secondary: t.gun(lang, l.Secondary),
	}
}

func (t *Translator) Has(lang string) bool { _, ok := t.locales[lang]; return ok }

func (t *Translator) Default() string { return t.def }

func (t *Translator) LangName(code string) string {
	return t.locales[code].Name + " " + t.locales[code].Emoji
}

func (t *Translator) Languages() []string {
	out := make([]string, 0, len(t.locales))
	for lang := range t.locales {
		out = append(out, lang)
	}
	sort.Strings(out)
	return out
}
