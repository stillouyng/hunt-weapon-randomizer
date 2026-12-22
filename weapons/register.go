package weapons

var familyRegistry []Gun

func RegisterFamily(family []Gun) {
	familyRegistry = append(familyRegistry, family...)
}
