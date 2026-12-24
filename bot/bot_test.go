package bot

import (
	"hunt-showdown/i18n"
	"strings"
	"sync"
	"testing"
)

func TestMemoryStore_Lang_UnknownUser(t *testing.T) {
	store := NewMemoryStore()

	lang, ok := store.Lang(123)

	if ok {
		t.Errorf("expected no language, got %q", lang)
	}
}

func TestMemoryStore_SetLang(t *testing.T) {
	store := NewMemoryStore()

	store.SetLang(123, "en")

	got, ok := store.Lang(123)

	if !ok {
		t.Fatal("expected language to exist")
	}

	if got != "en" {
		t.Errorf("got %q, want %q", got, "en")
	}
}

func TestMemoryStore_SetLang_Overwrite(t *testing.T) {
	store := NewMemoryStore()

	store.SetLang(123, "en")
	store.SetLang(123, "ru")

	got, ok := store.Lang(123)

	if !ok {
		t.Fatal("expected language to exist")
	}

	if got != "ru" {
		t.Errorf("got %q, want ru", got)
	}
}

func TestMemoryStore_IndependentUsers(t *testing.T) {
	store := NewMemoryStore()

	store.SetLang(123, "en")
	store.SetLang(456, "ru")

	tests := []struct {
		userID int64
		want   string
	}{
		{123, "en"},
		{456, "ru"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got, ok := store.Lang(tt.userID)

			if !ok {
				t.Fatalf("expected language for user %d", tt.userID)
			}

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMemoryStore_ConcurrentAccess(t *testing.T) {
	store := NewMemoryStore()

	const goroutines = 100

	var wg sync.WaitGroup

	for i := range goroutines {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			id := int64(i % 10)

			store.SetLang(id, "en")
			store.Lang(id)
		}(i)
	}

	wg.Wait()
}

func TestFormatGun(t *testing.T) {
	gun := i18n.LocalizedGun{
		Gun:    "Mosin-Nagant",
		Family: "Mosin",
		Ammo: []i18n.LocalizedAmmo{
			{Class: "Long", Type: "FMJ"},
			{Class: "Long", Type: "Poison"},
		},
	}

	got := formatGun("Primary", gun)

	want := "Primary: <b>Mosin-Nagant</b> (Mosin)\n" +
		" • Long – FMJ\n" +
		" • Long – Poison\n"

	if got != want {
		t.Errorf("formatGun() = %q, want %q", got, want)
	}
}

func TestFormatGun_NoAmmo(t *testing.T) {
	gun := i18n.LocalizedGun{
		Gun:    "Mosin-Nagant",
		Family: "Mosin",
	}

	got := formatGun("Primary", gun)

	want := "Primary: <b>Mosin-Nagant</b> (Mosin)\n"

	if got != want {
		t.Errorf("formatGun() = %q, want %q", got, want)
	}
}

func TestFormatLoadout(t *testing.T) {
	tr, err := i18n.New("en")
	if err != nil {
		t.Fatal(err)
	}

	loadout := i18n.LocalizedLoadout{
		Primary: i18n.LocalizedGun{
			Gun:    "Mosin-Nagant",
			Family: "Mosin",
		},
		Secondary: i18n.LocalizedGun{
			Gun:    "Caldwell Conversion",
			Family: "Caldwell",
		},
	}

	got := formatLoadout(tr, "en", loadout)

	want := formatTitle(
		tr.UI("en", string(MessagePresetType)),
		tr.UI("en", string(MessagePresetName)),
		loadout.Meta,
	) + "\n" + formatGun(
		tr.UI("en", string(MessagePrimary)), loadout.Primary,
	) + "\n" + formatGun(
		tr.UI("en", string(MessageSecondary)), loadout.Secondary,
	) + "\n" + formatTools(tr.UI("en", string(MessageTools)), loadout.Tools) + "\n" + formatConsumables(
		tr.UI("en", string(MessageConsumables)), loadout.Consumables,
	)

	if got != want {
		t.Errorf("formatLoadout() = %q, want %q", got, want)
	}
}

func TestHandlers_Lang(t *testing.T) {
	store := NewMemoryStore()

	tr, err := i18n.New("en")
	if err != nil {
		t.Fatal(err)
	}

	h := &Handlers{
		tr:    tr,
		users: store,
	}

	if got := h.lang(123); got != tr.Default() {
		t.Errorf("got %q, want default %q", got, tr.Default())
	}

	store.SetLang(123, "ru")

	if got := h.lang(123); got != "ru" {
		t.Errorf("got %q, want %q", got, "ru")
	}
}

func assertTranslated(t *testing.T, lang, id, got string) {
	t.Helper()

	if strings.TrimSpace(got) == "" {
		t.Errorf("[%s] empty translation for %s", lang, id)
		return
	}
	if got == id {
		t.Errorf("[%s] missing translation for %s", lang, id)
	}
}

func TestLocalesUI(t *testing.T) {
	tr, err := i18n.New("en")
	if err != nil {
		t.Fatalf("failed to initialize translator: %v", err)
	}

	for _, lang := range tr.Languages() {
		for _, message := range MessageTextsList {
			assertTranslated(t, lang, string(message), tr.UI(lang, string(message)))
		}
	}
}
