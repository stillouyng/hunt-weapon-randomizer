package main

import (
	_ "hunt-showdown/weapons/families"
	"hunt-showdown/weapons/localization"
	_ "hunt-showdown/weapons/localization"
	"log"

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
		if slotsLeft == 0 {
			break
		}
		if slotsLeft != MAX_SIZE {
			catalog = randomizer.FilterByAvailableSlots(catalog, slotsLeft)
		}
		family := randomizer.RandomFamily(catalog, rng)
		fmt.Printf("Chosen Family: %s, (%d variants)\n", family.ID, len(family.Variants))

		gun := randomizer.RandomWeaponType(family, rng)
		fmt.Printf("Chosen Weapon: %s\n", gun.ID)

		ammo := randomizer.RandomGunAmmo(gun, rng)
		for i, item := range ammo {
			fmt.Printf("Chosen Ammo #%d: %s (Type: %s)\n", i+1, item.Type, item.Class)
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
	fmt.Print("-----------------------------------\n")
	fmt.Printf("Loadout is:\nPrimary Gun: %s, (Ammo: %s)\nSecondary Gun: %s, (Ammo: %s)\n", loadout.Primary.GunID, loadout.Primary.Ammo, loadout.Secondary.GunID, loadout.Secondary.Ammo)
	fmt.Print("-----------------------------------\n")

	tr, err := localization.New("en")
	if err != nil {
		log.Fatal(err)
	}
	view := tr.Translate(loadout, "ru")
	fmt.Printf("Loadout is: %s", view)
}
