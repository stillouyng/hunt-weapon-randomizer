package consumables

type Category struct {
	ID string
}

type Item struct {
	ID       string
	Category Category
}

type ConsumableCatalog struct {
	Items []Item
}

type ConsumablePick struct {
	ID       string
	Category string
}

type Set struct {
	Consumables []ConsumablePick
}
