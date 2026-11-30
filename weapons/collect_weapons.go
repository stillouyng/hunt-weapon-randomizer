package weapons

func CollectWeapons() WeaponCatalog {
	return WeaponCatalog{
		Families: familyRegistry,
	}
}

func (c WeaponCatalog) AllFamilyNames() []string {
	var names = make([]string, 0, len(c.Families))

	for _, item := range c.Families {
		names = append(names, item.Name)
	}

	return names
}
