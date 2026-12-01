package main

import (
	"fmt"
	"hunt-showdown/randomizer"
	_ "hunt-showdown/weapons/families"
	_ "hunt-showdown/weapons/localization"
)

func main() {
	loadout := randomizer.GenerateLoadout()
	fmt.Println(loadout)
}
