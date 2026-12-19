package consumables

import (
	"reflect"
	"testing"
)

func TestAllCategoryNames(t *testing.T) {
	catalog := ConsumableCatalog{
		Items: []Item{
			{ID: "item_1", Category: Category{ID: "throwable"}},
			{ID: "item_2", Category: Category{ID: "placeable"}},
		},
	}

	got := catalog.AllConsumableCategories()

	want := []string{"throwable", "placeable"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
