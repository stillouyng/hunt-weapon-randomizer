package main

import (
	"context"
	"hunt-showdown/bot"
	"hunt-showdown/i18n"
	_ "hunt-showdown/i18n"
	"hunt-showdown/weapons"
	_ "hunt-showdown/weapons/families"
	"log"
	"os"
	"os/signal"

	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(".env"); err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	tr, _ := i18n.New("en")
	catalog := weapons.CollectWeapons()
	if err := bot.Run(ctx, os.Getenv("TG_TOKEN"), tr, catalog); err != nil {
		log.Fatal(err)
	}
}
