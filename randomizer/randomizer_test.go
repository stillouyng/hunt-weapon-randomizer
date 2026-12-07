package randomizer

import (
	"hunt-showdown/weapons"
	"io"
	"log/slog"
	"math/rand"
	"reflect"
	"slices"
	"testing"
)

func testLogger() *slog.Logger {
	return slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)
}

func testRNG(seed int64) *rand.Rand {
	return rand.New(rand.NewSource(seed))
}

func TestFilterByAvailableSlots(t *testing.T) {
	catalog := weapons.WeaponCatalog{
		Families: []weapons.GunFamily{
			{
				ID: "rifles",
				Variants: []weapons.Gun{
					{ID: "rifle_1", Slots: 2},
					{ID: "rifle_2", Slots: 3},
					{ID: "rifle_3", Slots: 4},
				},
			},
			{
				ID: "pistols",
				Variants: []weapons.Gun{
					{ID: "pistol_1", Slots: 1},
					{ID: "pistol_2", Slots: 2},
				},
			},
			{
				ID: "heavy",
				Variants: []weapons.Gun{
					{ID: "heavy_1", Slots: 5},
				},
			},
		},
	}

	got := FilterByAvailableSlots(catalog, 2)

	if len(got.Families) != 2 {
		t.Fatalf("expected 2 families, got %d", len(got.Families))
	}

	if got.Families[0].ID != "rifles" {
		t.Errorf("expected rifles, got %s", got.Families[0].ID)
	}

	if len(got.Families[0].Variants) != 1 {
		t.Errorf("expected 1 rifle, got %d", len(got.Families[0].Variants))
	}

	if got.Families[1].ID != "pistols" {
		t.Errorf("expected pistols, got %s", got.Families[1].ID)
	}

	if len(got.Families[1].Variants) != 2 {
		t.Errorf("expected 2 pistols, got %d", len(got.Families[1].Variants))
	}
}

func TestRandomFamily(t *testing.T) {
	catalog := weapons.WeaponCatalog{
		Families: []weapons.GunFamily{
			{ID: "rifles"},
			{ID: "pistols"},
			{ID: "shotguns"},
		},
	}

	rng := rand.New(rand.NewSource(42))

	got := RandomFamily(catalog, rng)

	if got.ID != "shotguns" {
		t.Errorf("expected shotguns, got %s", got.ID)
	}
}

func TestRandomWeaponType(t *testing.T) {
	family := weapons.GunFamily{
		ID: "rifles",
		Variants: []weapons.Gun{
			{ID: "rifle_1"},
			{ID: "rifle_2"},
		},
	}

	rng := rand.New(rand.NewSource(42))

	got := RandomWeaponType(family, rng)

	if got.ID != "rifle_2" {
		t.Errorf("expected rifle_2, got %s", got.ID)
	}
}

func TestRandomAmmo(t *testing.T) {
	group := weapons.AmmoGroup{
		Class: weapons.AmmoClassSpecial,
		Types: []weapons.AmmoType{
			weapons.AmmoRegular,
			weapons.AmmoExplosiveBolt,
		},
	}

	rng := rand.New(rand.NewSource(42))

	got := RandomAmmo(group, rng)

	if got != weapons.AmmoExplosiveBolt {
		t.Errorf("expected AmmoExplosiveBolt,, got %s", got)
	}
}

func TestRandomGunAmmo(t *testing.T) {
	gun := weapons.Gun{
		Ammo: []weapons.AmmoGroup{
			{
				Class: "compact",
				Types: []weapons.AmmoType{
					weapons.AmmoRegular,
					weapons.AmmoExplosiveBolt,
				},
			},
			{
				Class: "long",
				Types: []weapons.AmmoType{
					weapons.AmmoRegular,
					weapons.AmmoDragonBreath,
				},
			},
		},
	}

	rng := rand.New(rand.NewSource(42))

	got := RandomGunAmmo(gun, rng)

	if len(got) != 2 {
		t.Fatalf("expected 2 ammo picks, got %d", len(got))
	}

	for i, pick := range got {
		group := gun.Ammo[i]

		if pick.Class != group.Class {
			t.Errorf("expected class %s, got %s", group.Class, pick.Class)
		}

		found := slices.Contains(group.Types, pick.Type)

		if !found {
			t.Errorf("selected ammo %s doesn't belong to group %s",
				pick.Type, group.Class)
		}
	}
}

func TestGenerateLoadout(t *testing.T) {
	catalog := weapons.WeaponCatalog{
		Families: []weapons.GunFamily{
			{
				ID: "rifles",
				Variants: []weapons.Gun{
					{ID: "rifle_1", Slots: 2},
					{ID: "rifle_2", Slots: 3},
				},
			},
			{
				ID: "pistols",
				Variants: []weapons.Gun{
					{ID: "pistol_1", Slots: 1},
					{ID: "pistol_2", Slots: 2},
				},
			},
		},
	}

	got := GenerateWeaponSet(catalog, testLogger(), testRNG(42))

	if got.Primary.GunID == "" {
		t.Fatal("expected a primary weapon")
	}

	if got.Secondary.GunID == "" {
		t.Fatal("expected a secondary weapon")
	}
}

func TestGenerateLoadout_RespectsSlotLimit(t *testing.T) {
	catalog := weapons.WeaponCatalog{
		Families: []weapons.GunFamily{
			{
				ID: "rifles",
				Variants: []weapons.Gun{
					{ID: "rifle_1", Slots: 2},
					{ID: "rifle_2", Slots: 3},
					{ID: "rifle_3", Slots: 4},
					{ID: "rifle_4", Slots: 5},
				},
			},
		},
	}

	got := GenerateWeaponSet(catalog, testLogger(), testRNG(42))

	slots := map[string]int{
		"rifle_1": 2,
		"rifle_2": 3,
		"rifle_3": 4,
		"rifle_4": 5,
	}

	total := 0

	if got.Primary.GunID != "" {
		total += slots[got.Primary.GunID]
	}

	if got.Secondary.GunID != "" {
		total += slots[got.Secondary.GunID]
	}

	if total > 5 {
		t.Errorf("loadout exceeds slot limit: got %d, max 5", total)
	}
}

func TestGenerateLoadout_SlotsExhausted(t *testing.T) {
	catalog := weapons.WeaponCatalog{
		Families: []weapons.GunFamily{
			{
				ID: "rifles",
				Variants: []weapons.Gun{
					{ID: "rifle_1", Slots: 5},
				},
			},
		},
	}

	got := GenerateWeaponSet(catalog, testLogger(), testRNG(42))

	if got.Primary.GunID == "" {
		t.Fatal("expected primary weapon")
	}

	if got.Secondary.GunID != "" {
		t.Errorf("expected empty secondary, got %s", got.Secondary.GunID)
	}
}

func TestGenerateLoadout_Deterministic(t *testing.T) {
	catalog := weapons.WeaponCatalog{
		Families: []weapons.GunFamily{
			{
				ID: "rifles",
				Variants: []weapons.Gun{
					{ID: "rifle_1", Slots: 2},
					{ID: "rifle_2", Slots: 3},
				},
			},
			{
				ID: "pistols",
				Variants: []weapons.Gun{
					{ID: "pistol_1", Slots: 1},
					{ID: "pistol_2", Slots: 2},
				},
			},
		},
	}

	first := GenerateWeaponSet(
		catalog,
		testLogger(),
		testRNG(42),
	)

	second := GenerateWeaponSet(
		catalog,
		testLogger(),
		testRNG(42),
	)

	if !reflect.DeepEqual(first, second) {
		t.Errorf("expected identical loadouts with identical seeds")
	}
}
