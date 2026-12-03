package consumables

func CollectConsumables() ConsumableCatalog {
	return ConsumableCatalog{
		Categories: consumablesCategoryRegistry,
	}
}

func (c ConsumableCatalog) AllConsumableCategories() []string {
	var categories = make([]string, 0, len(c.Categories))

	for _, category := range c.Categories {
		categories = append(categories, category.ID)
	}
	return categories
}
