package items

import "hunt-showdown/consumables"

func init() {
	consumables.RegisterConsumableCategory(NewShotCategory())
}

func NewShotCategory() consumables.Category {
	return consumables.Category{
		ID: "shot",
		Items: []consumables.Item{
			{ID: "vitality_shot"},
			{ID: "vitality_shot_weak"},
			{ID: "recovery_shot"},
			{ID: "antidote_shot"},
			{ID: "antidote_shot_weak"},
			{ID: "regeneration_shot"},
			{ID: "regeneration_shot_weak"},
			{ID: "stamina_shot"},
			{ID: "stamina_shot_weak"},
		},
	}
}
