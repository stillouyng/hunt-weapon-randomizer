package utils

import (
	"hunt-showdown/consumables"
	"hunt-showdown/weapons"
	"sync"
)

import "hunt-showdown/tools"

var (
	weaponsOnce sync.Once
	gunByID     map[string]weapons.Gun

	toolsOnce sync.Once
	toolsByID map[string]tools.Item

	consumablesOnce sync.Once
	consumablesByID map[string]string
)

func weaponsIndex() map[string]weapons.Gun {
	weaponsOnce.Do(func() {
		gunCollection := weapons.CollectWeapons()
		var gunByID map[string]weapons.Gun
		for _, family := range gunCollection.Families {
			for _, gun := range family.Variants {
				gunByID[gun.ID] = gun
			}
		}
	})
	return gunByID
}

func toolIndex() map[string]tools.Item {
	toolsOnce.Do(func() {
		cat := tools.NewToolsItemList()
		toolsByID = make(map[string]tools.Item, len(cat.Items))
		for _, it := range cat.Items {
			toolsByID[it.ID] = it
		}
	})
	return toolsByID
}

func consumableIndex() map[string]string {
	consumablesOnce.Do(func() {
		family := consumables.CollectConsumables()
		var consumablesByID map[string]string
		for _, cat := range family.Categories {
			for _, it := range cat.Items {
				consumablesByID[it.ID] = cat.ID
			}
		}
	})
	return consumablesByID
}

func GetGunByID(id string) weapons.GunPick {
	it, _ := weaponsIndex()[id]
	var selectedAmmo []weapons.AmmoPick
	for _, ammo := range it.Ammo {
		class := ammo.Class
		selectedAmmo = append(selectedAmmo, weapons.AmmoPick{
			Class: class,
			Type:  ammo.Types[0],
		})
	}
	return weapons.GunPick{
		FamilyID: "weapon", // incorrect
		GunID:    it.ID,
		Ammo:     selectedAmmo,
	}
}

func GetToolByID(id string) tools.ToolPick {
	it, _ := toolIndex()[id]
	var categories []string
	for _, cat := range it.Categories {
		categories = append(categories, cat.ID)
	}
	return tools.ToolPick{
		ID:         it.ID,
		Categories: categories,
	}
}

func GetConsumableByID(id string) consumables.ConsumablePick {
	it, _ := consumableIndex()[id]
	return consumables.ConsumablePick{
		ID:       id,
		Category: it,
	}
}
