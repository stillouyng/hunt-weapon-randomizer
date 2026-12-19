package consumables

var consumablesCategoryRegistry []Item

func RegisterConsumableCategory(items []Item) {
	consumablesCategoryRegistry = append(consumablesCategoryRegistry, items...)
}
