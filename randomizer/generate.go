package randomizer

import (
	"hunt-showdown/weapons"
	"log/slog"
	"math/rand"
)

func GenerateLoadout(catalog weapons.WeaponCatalog, logger *slog.Logger, rng *rand.Rand) weapons.Loadout {

	const MaxSize int = 5

	loadout := weapons.Loadout{}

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
		if i == 0 {
			loadout.Primary = weapons.GunPick{
				FamilyID: family.ID,
				GunID:    gun.ID,
				Ammo:     ammo,
			}
		} else {
			loadout.Secondary = weapons.GunPick{
				FamilyID: family.ID,
				GunID:    gun.ID,
				Ammo:     ammo,
			}
		}
		slotsLeft = slotsLeft - gun.Slots
	}
	logger.Debug(
		"Loadout is",
		"primary_gun", loadout.Primary.GunID,
		"primary_ammo", loadout.Primary.Ammo,
		"secondary_gun", loadout.Secondary.GunID,
		"secondary_ammo", loadout.Secondary.Ammo,
	)
	return loadout
}
