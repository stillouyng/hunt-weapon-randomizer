package weapons

func CollectWeapons() WeaponCatalog {
	return WeaponCatalog{
		Guns: familyRegistry,
	}
}

func (c WeaponCatalog) AllFamilyNames() []string {
	var names = make([]string, 0, len(c.Guns))

	for _, item := range c.Guns {
		names = append(names, item.ID)
	}

	return names
}
