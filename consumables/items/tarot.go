package items

import "hunt-showdown/consumables"

func init() {
	consumables.RegisterConsumableCategory(NewTarotCategory())
}

func NewTarotCategory() []consumables.Item {
	category := consumables.Category{ID: "tarot"}
	return []consumables.Item{
		{ID: "the_atlas", Category: category},
		{ID: "the_chariot", Category: category},
		{ID: "the_devil", Category: category},
		{ID: "the_empress", Category: category},
		{ID: "the_fool", Category: category},
		{ID: "the_garden", Category: category},
		{ID: "the_hanged_man", Category: category},
		{ID: "the_high_priestess", Category: category},
		{ID: "the_judgement", Category: category},
		{ID: "the_magician", Category: category},
		{ID: "the_pathfinder", Category: category},
		{ID: "the_sun", Category: category},
		{ID: "the_temperance", Category: category},
		{ID: "the_tower", Category: category},
		{ID: "the_world", Category: category},
	}
}
