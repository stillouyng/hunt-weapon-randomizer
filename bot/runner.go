package bot

import (
	"context"
	"hunt-showdown/consumables"
	"hunt-showdown/i18n"
	"hunt-showdown/tools"
	"hunt-showdown/weapons"
	"log/slog"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
)

func Run(ctx context.Context, token string, tr *i18n.Translator, wc weapons.WeaponCatalog, tc tools.ToolCatalog, cc consumables.ConsumableCatalog, store *Store, logger *slog.Logger) error {
	b, err := telego.NewBot(token)
	if err != nil {
		return err
	}

	updates, err := b.UpdatesViaLongPolling(ctx, nil)
	if err != nil {
		return err
	}

	bh, err := th.NewBotHandler(b, updates)
	if err != nil {
		return err
	}

	h := &Handlers{bot: b, tr: tr, users: store, wc: wc, tc: tc, cc: cc, logger: logger}

	bh.Handle(h.Start, th.CommandEqual("start"))
	bh.Handle(h.SetLang, th.CallbackDataPrefix("lang:"))
	bh.Handle(h.Random, th.CallbackDataEqual("menu:random"))
	bh.Handle(h.Settings, th.CallbackDataEqual("menu:settings"))
	bh.Handle(h.Menu, th.CallbackDataEqual("menu:main"))
	bh.Handle(h.ChooseLang, th.CallbackDataEqual("settings:lang"))
	bh.Handle(h.Back, th.CallbackDataEqual("settings:back"))
	bh.Handle(h.SetConfig, th.CallbackDataContains("settings:config"))

	go func() {
		<-ctx.Done()
		_ = bh.Stop()
	}()
	return bh.Start()

}
