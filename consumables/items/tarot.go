package items

import "hunt-showdown/consumables"

func init() {
	consumables.RegisterConsumableCategory(NewTarotCategory())
}

func NewTarotCategory() consumables.Category {
	return consumables.Category{
		ID: "tarot",
		Items: []consumables.Item{
			{ID: "the_atlas"},
			{ID: "the_chariot"},
			{ID: "the_devil"},
			{ID: "the_empress"},
			{ID: "the_fool"},
			{ID: "the_garden"},
			{ID: "the_hanged_man"},
			{ID: "the_high_priestess"},
			{ID: "the_judgement"},
			{ID: "the_magician"},
			{ID: "the_pathfinder"},
			{ID: "the_sun"},
			{ID: "the_temperance"},
			{ID: "the_tower"},
			{ID: "the_world"},
		},
	}
}
