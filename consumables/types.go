package consumables

type Item struct {
	ID string
}

type Category struct {
	ID    string
	Items []Item
}

type ConsumableCatalog struct {
	Categories []Category
}

type ConsumablePick struct {
	ID       string
	Category string
}

type Set struct {
	Consumables []ConsumablePick
}
