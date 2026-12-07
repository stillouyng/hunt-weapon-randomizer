package tools

type Category struct {
	ID string
}

type Item struct {
	ID         string
	Categories []Category
}

type ToolCatalog struct {
	Items []Item
}

type ToolPick struct {
	ID         string
	Categories []string
}

type Set struct {
	Tools []ToolPick
}
