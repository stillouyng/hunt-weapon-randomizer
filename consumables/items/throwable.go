package items

import "hunt-showdown/consumables"

func init() {
	consumables.RegisterConsumableCategory(NewThrowableCategory())
}

func NewThrowableCategory() consumables.Category {
	return consumables.Category{
		ID: "throwable",
		Items: []consumables.Item{
			{ID: "fire_bomb"},
			{ID: "hellfire_bomb"},
			{ID: "liquid_fire_bomb"},
			{ID: "dynamite_stick"},
			{ID: "dynamite_bundle"},
			{ID: "waxed_dynamite_stick"},
			{ID: "big_dynamite_bundle"},
			{ID: "sticky_bomb"},
			{ID: "frag_bomb"},
			{ID: "stalker_bettle"},
			{ID: "choke_bettle"},
			{ID: "fire_bettle"},
			{ID: "chaos_bomb"},
			{ID: "concertina_bomb"},
			{ID: "flash_bomb"},
			{ID: "hive_bomb"},
			{ID: "poison_bomb"},
		},
	}
}
