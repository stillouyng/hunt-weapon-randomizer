package weapons

import (
	"reflect"
	"testing"
)

func TestAllFamilyNames(t *testing.T) {
	catalog := WeaponCatalog{
		Guns: []Gun{
			{ID: "rifles"},
			{ID: "pistols"},
			{ID: "shotguns"},
		},
	}

	got := catalog.AllFamilyNames()

	want := []string{"rifles", "pistols", "shotguns"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
