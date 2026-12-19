package tools

type Category struct {
	ID string
}

type MetaInfo struct {
	Type string
}

type Item struct {
	ID         string
	Categories []Category
	Meta       MetaInfo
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
