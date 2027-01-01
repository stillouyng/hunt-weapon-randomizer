package loadout

import (
	"hunt-showdown/bot_types"
	"hunt-showdown/consumables"
	"hunt-showdown/randomizer"
	"hunt-showdown/tools"
	gutils "hunt-showdown/utils"
	"hunt-showdown/weapons"
	"math/rand"
)

type Preset struct {
	ID      string
	Chance  float64
	Loadout Loadout
}

type Presets struct {
	Presets []Preset
}

func CollectPresets(c weapons.WeaponCatalog, config bot_types.UserGenerationConfig, rng *rand.Rand) Presets {
	return Presets{
		Presets: []Preset{
			{
				ID:     "trapper",
				Chance: 0.6,
				Loadout: Loadout{
					Weapons: generateGunSet(c, [][]weapons.GunTag{{weapons.Silencer}, {weapons.Melee}}, []randomizer.TagMatch{randomizer.HasAll, randomizer.HasAll}, config.Quartermaster, rng),
					Tools: tools.Set{
						Tools: []tools.ToolPick{
							gutils.GetToolByID("alert_trip_mine"),
							gutils.GetToolByID("bear_trap"),
							gutils.GetToolByID("concertina_trip_mine"),
							gutils.GetToolByID("poison_trip_mine"),
						},
					},
					Consumables: consumables.Set{
						Consumables: []consumables.ConsumablePick{
							gutils.GetConsumableByID("dark_dynamite_satchel"),
							gutils.GetConsumableByID("vitality_shot"),
							gutils.GetConsumableByID("vitality_shot"),
							gutils.GetConsumableByID("regeneration_shot"),
						},
					},
				},
			},
			{
				ID:     "sniper",
				Chance: 0.5,
				Loadout: Loadout{
					Weapons: generateGunSet(c, [][]weapons.GunTag{{weapons.Scope200m, weapons.Scope100m}, {weapons.Silencer}}, []randomizer.TagMatch{randomizer.HasAtLeastOne, randomizer.HasAll}, config.Quartermaster, rng),
					Tools: tools.Set{
						Tools: []tools.ToolPick{
							gutils.GetToolByID("first_aid_kit"),
							gutils.GetToolByID("throwing_knife"),
							gutils.GetToolByID("alert_trip_mine"),
							gutils.GetToolByID("flare_pistol"),
						},
					},
					Consumables: consumables.Set{
						Consumables: []consumables.ConsumablePick{
							gutils.GetConsumableByID("the_hanged_man"),
							gutils.GetConsumableByID("the_empress"),
							gutils.GetConsumableByID("stamina_shot"),
							gutils.GetConsumableByID("dark_dynamite_satchel"),
						},
					},
				},
			},
			{
				ID:     "ghost",
				Chance: 0.2,
				Loadout: Loadout{
					Weapons: generateGunSet(c, [][]weapons.GunTag{{weapons.Silencer}, {weapons.Silencer}}, []randomizer.TagMatch{randomizer.HasAll, randomizer.HasAll}, config.Quartermaster, rng),
					Tools: tools.Set{
						Tools: []tools.ToolPick{
							gutils.GetToolByID("first_aid_kit"),
							gutils.GetToolByID("throwing_axe"),
							gutils.GetToolByID("flare_pistol"),
							gutils.GetToolByID("choke_bomb"),
						},
					},
					Consumables: consumables.Set{
						Consumables: []consumables.ConsumablePick{
							gutils.GetConsumableByID("regeneration_shot"),
							gutils.GetConsumableByID("regeneration_shot"),
							gutils.GetConsumableByID("vitality_shot"),
							gutils.GetConsumableByID("stamina_shot"),
						},
					},
				},
			},
			{
				ID:     "shotgun",
				Chance: 0.2,
				Loadout: Loadout{
					Weapons: generateGunSet(c, [][]weapons.GunTag{{weapons.Shotgun}, {weapons.Normal}}, []randomizer.TagMatch{randomizer.HasAll, randomizer.HasAll}, config.Quartermaster, rng),
					Tools: tools.Set{
						Tools: []tools.ToolPick{
							gutils.GetToolByID("knuckle_knife"),
							gutils.GetToolByID("first_aid_kit"),
							gutils.GetToolByID("long_derringer"),
							gutils.GetToolByID("fusee"),
						},
					},
					Consumables: consumables.Set{
						Consumables: []consumables.ConsumablePick{
							gutils.GetConsumableByID("vitality_shot"),
							gutils.GetConsumableByID("regeneration_shot"),
							gutils.GetConsumableByID("vitality_shot"),
							gutils.GetConsumableByID("frag_bomb"),
						},
					},
				},
			},
			{
				ID:     "melee",
				Chance: 0.1,
				Loadout: Loadout{
					Weapons: weapons.Set{
						Guns: []weapons.GunPick{
							gutils.GetGunByID("bomb_lance"),
							gutils.GetGunByID("uppercut"),
						},
					},
					Tools: tools.Set{
						Tools: []tools.ToolPick{
							gutils.GetToolByID("throwing_knife"),
							gutils.GetToolByID("first_aid_kit"),
							gutils.GetToolByID("fusee"),
							gutils.GetToolByID("blank_fire_decoy"),
						},
					},
					Consumables: consumables.Set{
						Consumables: []consumables.ConsumablePick{
							gutils.GetConsumableByID("vitality_shot"),
							gutils.GetConsumableByID("regeneration_shot"),
							gutils.GetConsumableByID("stamina_shot"),
							gutils.GetConsumableByID("dynamite"),
						},
					},
				},
			},
		},
	}
}
