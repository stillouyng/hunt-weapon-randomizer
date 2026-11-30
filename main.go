package main

import (
	_ "hunt-showdown/weapons/families"

	"fmt"
	"hunt-showdown/randomizer"
	"hunt-showdown/weapons"
	"math/rand"
	"time"
)

const MAX_SIZE int = 5

func main() {

	loadout := weapons.Loadout{}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	catalog := weapons.CollectWeapons()

	// Test
	x := 0
	for _, family := range catalog.Families {
		x += len(family.Variants)
	}
	fmt.Printf("Total weapons: %d\n", x)
	// End test

	slotsLeft := MAX_SIZE

	for i := range 2 {

		fmt.Printf("Choosing #%d weapon\nSlots left: %d\n", i+1, slotsLeft)
		if slotsLeft != MAX_SIZE {
			catalog = randomizer.FilterByAvailableSlots(catalog, slotsLeft)
		}
		family := randomizer.RandomFamily(catalog, rng)
		fmt.Printf("Chosen Family: %s, (%d variants)\n", family.Name, len(family.Variants))

		gun := randomizer.RandomWeaponType(family, rng)
		fmt.Printf("Chosen Weapon: %s\n", gun.Name)

		ammunition := randomizer.RandomGunAmmo(gun, rng)
		for i, item := range ammunition.Ammo {
			fmt.Printf("Chosen Ammo #%d: %s (Type: %s)\n", i+1, item.Type, item.Class)
		}
		if i == 0 {
			loadout.Primary = weapons.GunSelection{
				Family:     family,
				Gun:        gun,
				Ammunition: ammunition,
			}
		} else {
			loadout.Secondary = weapons.GunSelection{
				Family:     family,
				Gun:        gun,
				Ammunition: ammunition,
			}
		}
		slotsLeft = slotsLeft - gun.Slots
	}
	fmt.Print("-----------------------------------\n")
	fmt.Printf("Loadout is:\nPrimary Gun: %s (Slots: %d), (Ammo: %s)\nSecondary Gun: %s (Slots: %d), (Ammo: %s)", loadout.Primary.Gun.Name, loadout.Primary.Gun.Slots, loadout.Primary.Ammunition, loadout.Secondary.Gun.Name, loadout.Secondary.Gun.Slots, loadout.Secondary.Ammunition)
}
