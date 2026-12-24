package loadout

import (
	"hunt-showdown/bot_types"
	"hunt-showdown/consumables"
	"hunt-showdown/randomizer"
	"hunt-showdown/tools"
	"hunt-showdown/utils"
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
	// Todo: Take that trash outta here
	var trapperSlotsLeft int
	if config.Quartermaster {
		trapperSlotsLeft = 6
	} else {
		trapperSlotsLeft = 5
	}
	trapperPrimary := randomizer.RandomGunByMeta(c, trapperSlotsLeft, weapons.TypeSilencer, rng)
	trapperSlotsLeft = trapperSlotsLeft - trapperPrimary.Slots
	trapperSecondary := randomizer.RandomGunByMeta(c, trapperSlotsLeft, weapons.TypeMelee, rng)
	return Presets{
		Presets: []Preset{
			{
				ID:     "trapper",
				Chance: 0.6,
				Loadout: Loadout{
					Weapons: weapons.Set{
						Guns: []weapons.GunPick{
							randomizer.ConvertGunToGunPick(trapperPrimary, rng),
							randomizer.ConvertGunToGunPick(trapperSecondary, rng),
						},
					},
					Tools: tools.Set{
						Tools: []tools.ToolPick{
							utils.GetToolByID("alert_trip_mine"),
							utils.GetToolByID("bear_trap"),
							utils.GetToolByID("concertina_trip_mine"),
							utils.GetToolByID("poison_trip_mine"),
						},
					},
					Consumables: consumables.Set{
						Consumables: []consumables.ConsumablePick{
							utils.GetConsumableByID("dark_dynamite_satchel"),
							utils.GetConsumableByID("vitality_shot"),
							utils.GetConsumableByID("vitality_shot"),
							utils.GetConsumableByID("regeneration_shot"),
						},
					},
				},
			},
		},
	}
}
