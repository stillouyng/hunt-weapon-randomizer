package randomizer

import (
	"fmt"
	"hunt-showdown/consumables"
	"hunt-showdown/tools"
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

	got := GenerateWeaponSet(catalog, false, testLogger(), testRNG(42))

	if got.Guns[0].GunID == "" {
		t.Fatal("expected a primary weapon")
	}

	if got.Guns[1].GunID == "" {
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

	got := GenerateWeaponSet(catalog, false, testLogger(), testRNG(42))

	slots := map[string]int{
		"rifle_1": 2,
		"rifle_2": 3,
		"rifle_3": 4,
		"rifle_4": 5,
	}

	total := 0

	if len(got.Guns) < 0 {
		total += slots[got.Guns[0].GunID]
	}

	if len(got.Guns) > 1 {
		total += slots[got.Guns[1].GunID]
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

	got := GenerateWeaponSet(catalog, false, testLogger(), testRNG(42))

	if len(got.Guns) < 0 {
		t.Fatal("expected primary weapon")
	}

	if len(got.Guns) > 1 {
		t.Errorf("expected empty secondary, got %s", got.Guns[1].GunID)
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
		false,
		testLogger(),
		testRNG(42),
	)

	second := GenerateWeaponSet(
		catalog,
		false,
		testLogger(),
		testRNG(42),
	)

	if !reflect.DeepEqual(first, second) {
		t.Errorf("expected identical loadouts with identical seeds")
	}
}

func TestGenerateWeaponSet_GeneratesSixWithQm(t *testing.T) {
	catalog := weapons.WeaponCatalog{
		Families: []weapons.GunFamily{
			{
				ID: "rifles",
				Variants: []weapons.Gun{
					{ID: "rifle_1", Slots: 4},
				},
			},
			{
				ID: "pistols",
				Variants: []weapons.Gun{
					{ID: "pistol_1", Slots: 2},
				},
			},
		},
	}

	weaponSet := GenerateWeaponSet(
		catalog,
		true,
		testLogger(),
		testRNG(42),
	)
	if len(weaponSet.Guns) < 2 {
		t.Errorf("GenerateWeaponSet should handle the quartermaster trait.")
	}
}

func TestGenerateToolSet_ExactlyFour(t *testing.T) {
	catalog := tools.NewToolsItemList()

	toolset := GenerateToolSet(catalog, true, true, testLogger(), testRNG(42))

	want := 4
	got := len(toolset.Tools)
	if got != want {
		t.Errorf("expected %d tools, got %d", want, got)
	}
}

func TestGenerateToolSet_OneMelee(t *testing.T) {
	catalog := tools.NewToolsItemList()

	toolset := GenerateToolSet(catalog, true, true, testLogger(), testRNG(43))
	want := "throwing_spear"
	got := toolset.Tools[0].ID

	if want != got {
		t.Errorf("expected %s, got %s", want, got)
	}
}

func TestGenerateToolSet_OneHealing(t *testing.T) {
	catalog := tools.NewToolsItemList()

	toolset := GenerateToolSet(catalog, true, true, testLogger(), testRNG(43))
	want := "healing"
	got := toolset.Tools[1].Categories

	if !slices.Contains(got, want) {
		t.Errorf("Second item should be for healing: expected %s, got %s", want, got)
	}
}

func TestGenerateToolSet_PositionsRespectMeta(t *testing.T) {
	catalog := tools.NewToolsItemList()

	toolset := GenerateToolSet(catalog, true, true, testLogger(), testRNG(43))

	firstItem := "throwing_spear"
	secondItem := "first_aid_kit"

	if firstItem != toolset.Tools[0].ID {
		t.Errorf("First item should be %s, got %s", firstItem, toolset.Tools[0].ID)
	}
	if secondItem != toolset.Tools[1].ID {
		t.Errorf("Second item should be %s, got %s", secondItem, toolset.Tools[1].ID)
	}
	var categories []string
	for _, index := range []int{2, 3} {
		for _, cat := range toolset.Tools[index].Categories {
			categories = append(categories, cat)
		}
	}
	for _, cat := range []string{"melee", "healing"} {
		if slices.Contains(categories, cat) {
			t.Errorf("Third and Four items shouldn't be melee/healing, got: %s and %s", toolset.Tools[2].Categories, toolset.Tools[3].Categories)
			break
		}
	}
}

func TestGenerateToolSet_RandomSlotsAreIndependent(t *testing.T) {

	catalog := tools.NewToolsItemList()

	toolset := GenerateToolSet(catalog, true, true, testLogger(), testRNG(42))

	if toolset.Tools[2].ID == toolset.Tools[3].ID {
		t.Errorf("Generated tools should not have the same ID, third: %v, fourth: %v", toolset.Tools[2].ID, toolset.Tools[3].ID)
	}
}

func TestGenerateToolSet_Deterministic(t *testing.T) {
	catalog := tools.NewToolsItemList()

	a := GenerateToolSet(catalog, true, true, testLogger(), testRNG(10))
	b := GenerateToolSet(catalog, true, true, testLogger(), testRNG(10))
	if !reflect.DeepEqual(a, b) {
		t.Errorf("Generated with the same seed tools should be equal")
	}
}

func TestGenerateToolSet_KnifeNotNecessary(t *testing.T) {
	catalog := tools.NewToolsItemList()

	toolSetWithoutKnife := GenerateToolSet(catalog, false, true, testLogger(), testRNG(100))
	toolSetWithKnife := GenerateToolSet(catalog, true, true, testLogger(), testRNG(100))
	if toolSetWithoutKnife.Tools[0].ID == toolSetWithKnife.Tools[0].ID {
		t.Errorf("Flag `knifeNeeded` isn't working:\n - Without flag: %s\n - With flag: %s", toolSetWithoutKnife.Tools, toolSetWithKnife.Tools)
	}
}

func TestGenerateToolSet_FirstAidNotNecessary(t *testing.T) {
	catalog := tools.NewToolsItemList()

	toolSetWithoutFirstAid := GenerateToolSet(catalog, true, false, testLogger(), testRNG(353))
	toolSetWithFirstAid := GenerateToolSet(catalog, true, true, testLogger(), testRNG(353))

	if toolSetWithoutFirstAid.Tools[1].ID == toolSetWithFirstAid.Tools[1].ID {
		t.Errorf("Flag `aidNeeded` isn't working:\n - Without flag: %s\n - With flag: %s", toolSetWithoutFirstAid.Tools, toolSetWithFirstAid.Tools)
	}
}

func TestGenerateConsumables_ExactFour(t *testing.T) {
	catalog := consumables.ConsumableCatalog{
		Items: []consumables.Item{
			{
				ID:       "dark_dynamite_satchel",
				Category: consumables.Category{ID: "melee"},
			},
			{
				ID:       "ammo_box",
				Category: consumables.Category{ID: "cat2"},
			},
			{
				ID:       "tool_box",
				Category: consumables.Category{ID: "car3"},
			},
			{
				ID:       "medical_pack",
				Category: consumables.Category{ID: "cat4"},
			},
			{
				ID:       "random_stuff",
				Category: consumables.Category{ID: "cat5"},
			},
		},
	}

	consSet := GenerateConsumableSet(catalog, testLogger(), testRNG(42))
	want := 4
	got := len(consSet.Consumables)
	fmt.Printf("Got: %v", consSet)
	if want != got {
		t.Errorf("expected %d consumables, got %d", want, got)
	}
}
