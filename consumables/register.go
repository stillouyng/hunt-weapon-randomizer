package consumables

var consumablesCategoryRegistry []Category

func RegisterConsumableCategory(family Category) {
	consumablesCategoryRegistry = append(consumablesCategoryRegistry, family)
}
