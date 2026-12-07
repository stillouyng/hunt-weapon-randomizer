package randomizer

import (
	"hunt-showdown/weapons"
	"log/slog"
	"math/rand"
)

func GenerateWeaponSet(catalog weapons.WeaponCatalog, logger *slog.Logger, rng *rand.Rand) weapons.Set {

	const MaxSize int = 5 // That one is about to be changed asa we handle the "Quartermaster" trait.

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
	logger.Debug(
		"Loadout is",
		"primary_gun", loadout.Guns[0].GunID,
		"primary_ammo", loadout.Guns[0].Ammo,
		"secondary_gun", loadout.Guns[1].GunID,
		"secondary_ammo", loadout.Guns[1].Ammo,
	)
	return loadout
}
