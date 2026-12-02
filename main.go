package main

import (
	"context"
	"hunt-showdown/bot"
	"hunt-showdown/i18n"
	_ "hunt-showdown/i18n"
	"hunt-showdown/weapons"
	_ "hunt-showdown/weapons/families"
	"log/slog"
	"os"
	"os/signal"

	"github.com/joho/godotenv"
)

func main() {

	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}),
	)

	logger.Info("Successfully started")
	if err := godotenv.Load(".env"); err != nil {
		logger.Error(
			"Fatal error",
			"description", err,
		)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	tr, _ := i18n.New("en")
	catalog := weapons.CollectWeapons()
	if err := bot.Run(ctx, os.Getenv("TG_TOKEN"), tr, catalog, logger); err != nil {
		logger.Error(
			"Fatal error",
			"description", err,
		)
	}
}
