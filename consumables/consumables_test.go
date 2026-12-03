package consumables

import (
	"reflect"
	"testing"
)

func TestAllCategoryNames(t *testing.T) {
	catalog := ConsumableCatalog{
		Categories: []Category{
			{ID: "throwable"},
			{ID: "placeable"},
		},
	}

	got := catalog.AllConsumableCategories()

	want := []string{"throwable", "placeable"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
