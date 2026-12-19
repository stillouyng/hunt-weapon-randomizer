package items

import "hunt-showdown/consumables"

func init() {
	consumables.RegisterConsumableCategory(NewPlaceableCategory())
}

func NewPlaceableCategory() []consumables.Item {
	category := consumables.Category{
		ID: "placeable",
	}
	return []consumables.Item{
		{
			ID:       "dark_dynamite_satchel",
			Category: category,
		},
		{
			ID:       "ammo_box",
			Category: category,
		},
		{
			ID:       "tool_box",
			Category: category,
		},
		{
			ID:       "medical_pack",
			Category: category,
		},
	}
}
