package items

import "hunt-showdown/consumables"

func init() {
	consumables.RegisterConsumableCategory(NewShotCategory())
}

func NewShotCategory() []consumables.Item {
	category := consumables.Category{ID: "shot"}
	return []consumables.Item{
		{ID: "vitality_shot", Category: category},
		{ID: "vitality_shot_weak", Category: category},
		{ID: "recovery_shot", Category: category},
		{ID: "antidote_shot", Category: category},
		{ID: "antidote_shot_weak", Category: category},
		{ID: "regeneration_shot", Category: category},
		{ID: "regeneration_shot_weak", Category: category},
		{ID: "stamina_shot", Category: category},
		{ID: "stamina_shot_weak", Category: category},
	}
}
