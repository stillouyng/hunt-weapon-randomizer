package randomizer

import (
	"hunt-showdown/consumables"
	"hunt-showdown/tools"
	"hunt-showdown/weapons"
	"log/slog"
	"math/rand"
)

func GenerateWeaponSet(catalog weapons.WeaponCatalog, logger *slog.Logger, rng *rand.Rand) weapons.Set {

	const MaxSize int = 5 // That one is about to be changed as soon as we handle the "Quartermaster" trait.

	loadout := weapons.Set{}

	slotsLeft := MaxSize

	for i := range 2 {
		logger.Debug(
			"Choosing weapon",
			"number", i+1,
			"slots_left", slotsLeft,
		)
		if slotsLeft == 0 {
			break
		}

		catalog = FilterByAvailableSlots(catalog, slotsLeft)

		family := RandomFamily(catalog, rng)
		logger.Debug(
			"Chosen Family",
			"family_id", family.ID,
			"variants", len(family.Variants),
		)

		gun := RandomWeaponType(family, rng)
		logger.Debug(
			"Chosen Weapon",
			"gun_id", gun.ID,
		)

		ammo := RandomGunAmmo(gun, rng)
		for i, item := range ammo {
			logger.Debug(
				"Chosen Ammo",
				"number", i+1,
				"ammo_type", item.Type,
				"ammo_class", item.Class,
			)
		}
		loadout.Guns = append(loadout.Guns, weapons.GunPick{
			FamilyID: family.ID,
			GunID:    gun.ID,
			Ammo:     ammo,
		},
		)
		slotsLeft = slotsLeft - gun.Slots
	}
	var primaryGun, primaryAmmo, secondaryGun, secondaryAmmo any

	if len(loadout.Guns) > 0 {
		primaryGun = loadout.Guns[0].GunID
		primaryAmmo = loadout.Guns[0].Ammo
	}
	if len(loadout.Guns) > 1 {
		secondaryGun = loadout.Guns[1].GunID
		secondaryAmmo = loadout.Guns[1].Ammo
	}

	logger.Debug(
		"Loadout is",
		"primary_gun", primaryGun,
		"primary_ammo", primaryAmmo,
		"secondary_gun", secondaryGun,
		"secondary_ammo", secondaryAmmo,
	)
	return loadout
}

func GenerateToolSet(catalog tools.ToolCatalog, logger *slog.Logger, rng *rand.Rand) tools.Set {
	logger.Debug("--------------------------------")
	logger.Debug("Tool generator started.")

	// So, tools:
	// First item is melee.
	// Second one is for aid.
	// Third & Fourth are random.

	// ToDo: Fix the generation. Check `RandomToolExcept` - it works incorrectly. It could generate one item for both third and fourth places.
	toolSet := tools.Set{
		Tools: []tools.ToolPick{
			RandomToolByMeta(catalog, rng, "melee"),
			RandomToolByMeta(catalog, rng, "heal"),
			RandomToolExcept(catalog, rng, []string{"heal", "melee"}),
			RandomToolExcept(catalog, rng, []string{"heal", "melee"}),
		},
	}

	logger.Debug(
		"Tools generator finished: ",
		"tool_1", toolSet.Tools[0].ID,
		"tool_2", toolSet.Tools[1].ID,
		"tool_3", toolSet.Tools[2].ID,
		"tool_4", toolSet.Tools[3].ID,
	)

	return toolSet
}

func GenerateConsumableSet(catalog consumables.ConsumableCatalog, logger *slog.Logger, rng *rand.Rand) consumables.Set {
	logger.Debug("--------------------------------")
	logger.Debug("Consumable generator started.")

	// Rules
	// We can't take more than 4 items from the same category.
	// It's not important rn since we separate tools and consumables.

	var cons []consumables.ConsumablePick
	for range 4 {
		cons = append(cons, RandomConsumable(catalog, rng))
	}
	consSet := consumables.Set{
		Consumables: cons,
	}
	logger.Debug(
		"Consumable generator finished: ",
		"consumable_1", consSet.Consumables[0],
		"consumable_2", consSet.Consumables[1],
		"consumable_3", consSet.Consumables[2],
		"consumable_4", consSet.Consumables[3],
	)
	return consSet
}
