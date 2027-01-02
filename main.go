package main

import (
	"context"
	"database/sql"
	"hunt-showdown/bot"
	"hunt-showdown/consumables"
	_ "hunt-showdown/consumables/items"
	"hunt-showdown/i18n"
	_ "hunt-showdown/i18n"
	"hunt-showdown/storage/sqlite"
	"hunt-showdown/tools"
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

	logger.Info("Initializing the database")
	db, err := sqlite.OpenDatabase(ctx, "./data/hunt.db")
	if err != nil {
		logger.Error(
			"Fatal error",
			"description", err,
		)
	}

	defer func(db *sql.DB) {
		err = db.Close()
		if err != nil {
			logger.Error(
				"Fatal error",
				"description", err,
			)
		}
	}(db)

	if err = sqlite.Migrate(db); err != nil {
		logger.Error(
			"Fatal error",
			"description", err,
		)
	}

	logger.Info("Database migration complete")

	tr, _ := i18n.New("en")
	wc := weapons.CollectWeapons()
	tc := tools.CollectTools()
	cc := consumables.CollectConsumables()
	store := bot.NewStore(db)

	if err = bot.Run(ctx, os.Getenv("TG_TOKEN"), tr, wc, tc, cc, store, logger); err != nil {
		logger.Error(
			"Fatal error",
			"description", err,
		)
	}
}
