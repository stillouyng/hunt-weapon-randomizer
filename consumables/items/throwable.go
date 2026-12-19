package items

import "hunt-showdown/consumables"

func init() {
	consumables.RegisterConsumableCategory(NewThrowableCategory())
}

func NewThrowableCategory() []consumables.Item {
	category := consumables.Category{ID: "throwable"}
	return []consumables.Item{
		{ID: "fire_bomb", Category: category},
		{ID: "hellfire_bomb", Category: category},
		{ID: "liquid_fire_bomb", Category: category},
		{ID: "dynamite_stick", Category: category},
		{ID: "dynamite_bundle", Category: category},
		{ID: "waxed_dynamite_stick", Category: category},
		{ID: "big_dynamite_bundle", Category: category},
		{ID: "sticky_bomb", Category: category},
		{ID: "frag_bomb", Category: category},
		{ID: "stalker_bettle", Category: category},
		{ID: "choke_bettle", Category: category},
		{ID: "fire_bettle", Category: category},
		{ID: "chaos_bomb", Category: category},
		{ID: "concertina_bomb", Category: category},
		{ID: "flash_bomb", Category: category},
		{ID: "hive_bomb", Category: category},
		{ID: "poison_bomb", Category: category},
	}
}
