package i18n

import (
	"hunt-showdown/weapons"
	_ "hunt-showdown/weapons/families"
	"strings"
	"testing"
)

func assertTranslationExists(
	t *testing.T,
	translations map[string]string,
	id string,
) {
	t.Helper()

	value, ok := translations[id]
	if !ok {
		t.Errorf("missing translation for ID %q", id)
		return
	}

	if strings.TrimSpace(value) == "" {
		t.Errorf("empty translation for ID %q", id)
	}
}

func assertTranslated(t *testing.T, lang, category, id, got string) {
	t.Helper()

	if strings.TrimSpace(got) == "" {
		t.Errorf("[%s] empty translation for %s %q", lang, category, id)
		return
	}
	if got == id {
		t.Errorf("[%s] missing translation for %s %q", lang, category, id)
	}
}

func TestTranslatorLookup(t *testing.T) {
	tr := &Translator{
		def: "en",
		locales: map[string]Locale{
			"en": {
				Weapons: map[string]string{
					"mosin": "Mosin-Nagant",
					"lebel": "Lebel 1886",
				},
			},
			"ru": {
				Weapons: map[string]string{
					"mosin": "Мосина-Нагана",
				},
			},
		},
	}

	tests := []struct {
		name string
		lang string
		id   string
		want string
	}{
		{"requested locale", "ru", "mosin", "Мосина-Нагана"},
		{"default fallback", "ru", "lebel", "Lebel 1886"},
		{"unknown locale", "fr", "mosin", "Mosin-Nagant"},
		{"unknown ID", "ru", "unknown", "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tr.weapon(tt.lang, tt.id)

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNew(t *testing.T) {
	tr, err := New("en")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if !tr.Has("en") {
		t.Fatal("default locale was not loaded")
	}

	if tr.Default() != "en" {
		t.Errorf("default = %q, want %q", tr.Default(), "en")
	}

	if len(tr.Languages()) == 0 {
		t.Fatal("expected at least one locale")
	}
}

func TestLocalesCoverWeaponCatalog(t *testing.T) {
	tr, err := New("en")
	if err != nil {
		t.Fatal(err)
	}

	catalog := weapons.CollectWeapons()

	for _, lang := range tr.Languages() {
		t.Run(lang, func(t *testing.T) {
			for _, family := range catalog.Families {
				assertTranslated(
					t, lang, "family",
					family.ID,
					tr.family(lang, family.ID),
				)

				for _, gun := range family.Variants {
					assertTranslated(
						t, lang, "weapon",
						gun.ID,
						tr.weapon(lang, gun.ID),
					)

					for _, ammo := range gun.Ammo {
						assertTranslated(
							t, lang, "ammo_class",
							string(ammo.Class),
							tr.ammoClass(lang, string(ammo.Class)),
						)

						for _, ammoType := range ammo.Types {
							assertTranslated(
								t, lang, "ammo_type",
								string(ammoType),
								tr.ammoType(lang, string(ammoType)),
							)
						}
					}
				}
			}
		})
	}
}

func TestLocalesTranslateCatalogIDs(t *testing.T) {
	tr, err := New("en")
	if err != nil {
		t.Fatalf("failed to initialize translator: %v", err)
	}

	catalog := weapons.CollectWeapons()
	for _, lang := range tr.Languages() {
		t.Run(lang, func(t *testing.T) {
			for _, family := range catalog.Families {
				assertTranslated(t, lang, "family", family.ID, tr.family(lang, family.ID))

				for _, gun := range family.Variants {
					assertTranslated(t, lang, "weapon", gun.ID, tr.weapon(lang, gun.ID))

					for _, ammo := range gun.Ammo {
						assertTranslated(t, lang, "ammo_class", string(ammo.Class), tr.ammoClass(lang, string(ammo.Class)))
						for _, ammoType := range ammo.Types {
							assertTranslated(t, lang, "ammo_type", string(ammoType), tr.ammoType(lang, string(ammoType)))
						}
					}
				}
			}
		})
	}
}
