package weapons

var familyRegistry []GunFamily

func RegisterFamily(family GunFamily) {
	familyRegistry = append(familyRegistry, family)
}
