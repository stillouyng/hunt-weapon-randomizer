package consumables

import (
	"slices"
)

func CollectConsumables() ConsumableCatalog {
	return ConsumableCatalog{
		Items: consumablesCategoryRegistry,
	}
}

func (c ConsumableCatalog) AllConsumableCategories() []string {
	var items = make([]string, 0, len(c.Items))

	for _, item := range c.Items {
		if !slices.Contains(items, item.Category.ID) {
			items = append(items, item.Category.ID)
		}
	}
	return items
}
