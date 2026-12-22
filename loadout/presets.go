package loadout

import (
	"hunt-showdown/consumables"
	"hunt-showdown/tools"
	"hunt-showdown/utils"
	"hunt-showdown/weapons"
)

type Preset struct {
	ID      string
	Chance  float64
	Loadout Loadout
}

type Presets struct {
	Presets []Preset
}

func CollectPresets() Presets {
	return Presets{
		Presets: []Preset{
			{
				ID:     "trapper",
				Chance: 0.6,
				Loadout: Loadout{
					Weapons: weapons.Set{
						Guns: []weapons.GunPick{
							// We need here a meta for guns prolly. Like `RandomGunByMeta(..., map[string]string{"Gun": "silencer", "ammo": "silenced"}.
							// But that means i have to update all gun families... Do i have a better solution? What's a chance of getting two melee then?
							// But it won't be a pain in the ass later, when new guns came out.
							// Should i refactor all guns to Catalog{ Guns: []Gun{ID string, Family Family{ID string}, Slots int, Meta Meta{Type string}}.
							// Smells like shit, but it could make the types match each other, huh.
							// But there a lot of unnecessary work, it seems like that.
							// But py script could help me!
							// But i don't wanna create it.
							// We can do it later, what do you think, we're fine already. It's working, right?
							// Take a new branch and create your changes - it's gonna be just fine. Yea, that's a deal.
							// And moreover, because there's no more Families - it's gonna work much faster and more logical, haha.
							// Yeah, i think that's the solution i was lookin for, huh
							// Cool, so the plan is:
							// 1. Rewrite all the guns to Gun{ID string, Family Family{ID string}, Slots int, Meta Meta{Type string}}.
							// 2. Rewrite all the tests/generation/random method which are working with it.
							// 3. Drink some beer.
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
