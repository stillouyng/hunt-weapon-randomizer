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
	consumablesByID map[string]consumables.Item
)

func weaponsIndex() map[string]weapons.Gun {
	weaponsOnce.Do(func() {
		gunCollection := weapons.CollectWeapons()
		gunByID = make(map[string]weapons.Gun, len(gunCollection.Guns))
		for _, gun := range gunCollection.Guns {
			gunByID[gun.ID] = gun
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

func consumableIndex() map[string]consumables.Item {
	consumablesOnce.Do(func() {
		cons := consumables.CollectConsumables()
		consumablesByID = make(map[string]consumables.Item, len(cons.Items))
		for _, it := range cons.Items {
			consumablesByID[it.ID] = it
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
		FamilyID: it.Family.ID,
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
		ID:       it.ID,
		Category: it.Category.ID,
	}
}
