package loadout

import (
	"hunt-showdown/bot_types"
	"hunt-showdown/consumables"
	"hunt-showdown/tools"
	"hunt-showdown/weapons"
	"io"
	"log/slog"
	"math/rand"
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

func TestLoadoutGeneration(t *testing.T) {
	cw := weapons.WeaponCatalog{
		Families: []weapons.GunFamily{
			{
				ID: "family_1",
				Variants: []weapons.Gun{
					{
						ID: "3_slots",
						Ammo: []weapons.AmmoGroup{
							{
								Class: "ammo_group_1",
								Types: []weapons.AmmoType{
									weapons.AmmoRegular,
									weapons.AmmoExplosiveBolt,
								},
							},
						},
						Slots: 3,
					},
					{
						ID: "4_slots",
						Ammo: []weapons.AmmoGroup{
							{
								Class: "ammo_group_1",
								Types: []weapons.AmmoType{
									weapons.AmmoRegular,
									weapons.AmmoSlug,
									weapons.AmmoSpitzer,
								},
							},
							{
								Class: "ammo_group_2",
								Types: []weapons.AmmoType{
									weapons.AmmoRegular,
									weapons.AmmoExplosiveBolt,
									weapons.AmmoChaosBolt,
								},
							},
						},
						Slots: 4,
					},
					{
						ID: "1_slot",
						Ammo: []weapons.AmmoGroup{
							{
								Class: "ammo_group_1",
								Types: []weapons.AmmoType{
									weapons.AmmoRegular,
									weapons.AmmoExplosiveBolt,
									weapons.AmmoChaosBolt,
								},
							},
							{
								Class: "ammo_group_2",
								Types: []weapons.AmmoType{
									weapons.AmmoRegular,
									weapons.AmmoExplosiveBolt,
									weapons.AmmoChaosBolt,
								},
							},
							{
								Class: "ammo_group_3",
								Types: []weapons.AmmoType{
									weapons.AmmoRegular,
									weapons.AmmoExplosiveBolt,
									weapons.AmmoChaosBolt,
								},
							},
						},
						Slots: 1,
					},
					{
						ID: "5_slots",
						Ammo: []weapons.AmmoGroup{
							{
								Class: "ammo_group_1",
								Types: []weapons.AmmoType{
									weapons.AmmoRegular,
									weapons.AmmoSlug,
									weapons.AmmoStarShell,
								},
							},
						},
						Slots: 5,
					},
				},
			},
		},
	}
	ct := tools.NewToolsItemList()
	cc := consumables.ConsumableCatalog{
		Items: []consumables.Item{
			{
				ID:       "consumable_1",
				Category: consumables.Category{ID: "category_1"},
			},
			{
				ID:       "consumable_2",
				Category: consumables.Category{ID: "category_1"},
			},
			{
				ID:       "consumable_3",
				Category: consumables.Category{ID: "category_2"},
			},
			{
				ID:       "consumable_4",
				Category: consumables.Category{ID: "category_2"},
			},
			{
				ID:       "consumable_5",
				Category: consumables.Category{ID: "category_2"},
			},
			{
				ID:       "consumable_6",
				Category: consumables.Category{ID: "category_3"},
			},
			{
				ID:       "consumable_7",
				Category: consumables.Category{ID: "category_4"},
			},
			{
				ID:       "consumable_8",
				Category: consumables.Category{ID: "category_5"},
			},
			{
				ID:       "consumable_9",
				Category: consumables.Category{ID: "category_5"},
			},
			{
				ID:       "consumable_10",
				Category: consumables.Category{ID: "category_6"},
			},
		},
	}

	loadout := GenerateLoadout(cw, ct, cc, bot_types.UserGenerationConfig{Knife: true, FirstAid: true, Quartermaster: false}, testLogger(), testRNG(40))

	wantWeapons := 2
	gotWeapons := len(loadout.Weapons.Guns)

	if gotWeapons != wantWeapons {
		t.Errorf("Want %d weapons, got %d", wantWeapons, gotWeapons)
	}

	wantTools := 4
	gotTools := len(loadout.Tools.Tools)

	if gotTools != wantTools {
		t.Errorf("Want %d tools, got %d", wantTools, gotTools)
	}

	if loadout.Tools.Tools[0].ID != "throwing_knife" {
		t.Errorf("Want melee as first tool, got %v", loadout.Tools.Tools[0].ID)
	}

	if !slices.Contains(loadout.Tools.Tools[1].Categories, "healing") {
		t.Errorf("Want healing as second tool, got %v", loadout.Tools.Tools[1].Categories)
	}

	wantConsumables := 4
	gotConsumables := len(loadout.Consumables.Consumables)

	if gotConsumables != wantConsumables {
		t.Errorf("Want %d consumables, got %d", wantConsumables, gotConsumables)
	}

}
