package items

import "hunt-showdown/consumables"

func init() {
	consumables.RegisterConsumableCategory(NewPlaceableCategory())
}

func NewPlaceableCategory() consumables.Category {
	return consumables.Category{
		ID: "placeable",
		Items: []consumables.Item{
			{ID: "dark_dynamite_satchel"},
			{ID: "ammo_box"},
			{ID: "tool_box"},
			{ID: "medical_pack"},
		},
	}
}
