package presets

import (
	"hunt-showdown/consumables"
	"hunt-showdown/loadout"
	"hunt-showdown/tools"
	"hunt-showdown/utils"
	"hunt-showdown/weapons"
)

func CollectPresets() Presets {
	return Presets{
		Presets: []Preset{
			{
				ID:     "trapper",
				Chance: 0.6,
				Loadout: loadout.Loadout{
					Weapons: weapons.Set{
						Guns: []weapons.GunPick{
							utils.GetGunByID("cavalry_saber"),
							utils.GetGunByID("vetterli_71_silencer"),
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
