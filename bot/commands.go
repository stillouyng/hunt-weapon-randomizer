package bot

import (
	"hunt-showdown/bot_types"
	"hunt-showdown/consumables"
	"hunt-showdown/i18n"
	loadout2 "hunt-showdown/loadout"
	"hunt-showdown/tools"
	"hunt-showdown/weapons"
	"log/slog"
	"math/rand"
	"strings"
	"time"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
)

type Handlers struct {
	bot    *telego.Bot
	tr     *i18n.Translator
	users  UserStore
	wc     weapons.WeaponCatalog
	tc     tools.ToolCatalog
	cc     consumables.ConsumableCatalog
	logger *slog.Logger
}

func (h *Handlers) lang(userID int64) string {
	if l, ok := h.users.Lang(userID); ok {
		return l
	}
	return h.tr.Default()
}

func (h *Handlers) config(userID int64) bot_types.UserGenerationConfig {
	if c, ok := h.users.Config(userID); ok {
		return c
	}
	return DefaultUserGenerationConfig()
}

func (h *Handlers) message(lang string, key MessageText) string {
	return h.tr.UI(lang, string(key))
}

func (h *Handlers) edit(ctx *th.Context, cq *telego.CallbackQuery, text string, kb *telego.InlineKeyboardMarkup) error {
	_ = h.bot.AnswerCallbackQuery(ctx, tu.CallbackQuery(cq.ID))
	_, err := h.bot.EditMessageText(ctx, &telego.EditMessageTextParams{
		ChatID:      tu.ID(cq.Message.GetChat().ID),
		MessageID:   cq.Message.GetMessageID(),
		ParseMode:   telego.ModeHTML,
		Text:        text,
		ReplyMarkup: kb,
	})
	return err
}

func (h *Handlers) Start(ctx *th.Context, u telego.Update) error {
	def := h.tr.Default()
	_, err := h.bot.SendMessage(ctx, tu.Message(
		tu.ID(u.Message.Chat.ID),
		h.message(def, MessageChooseLang),
	).WithReplyMarkup(langKeyboard(h.tr)))
	return err
}

func (h *Handlers) SetLang(ctx *th.Context, u telego.Update) error {
	cq := u.CallbackQuery
	code := strings.TrimPrefix(cq.Data, "lang:")
	if !h.tr.Has(code) {
		return nil
	}
	h.users.SetLang(cq.From.ID, code)
	return h.edit(ctx, cq, h.message(code, MessageMainMenu), mainMenu(h.tr, code))
}

func (h *Handlers) SetConfig(ctx *th.Context, u telego.Update) error {
	cq := u.CallbackQuery
	updatedField := strings.TrimPrefix(cq.Data, "settings:config:")
	switch updatedField {
	case "1", "knife_needed":
		h.users.SwitchConfigKnife(cq.From.ID)
	case "2", "aid_needed":
		h.users.SwitchConfigAid(cq.From.ID)
	case "3", "quartermaster":
		h.users.SwitchConfigQuartermaster(cq.From.ID)
	}
	lang := h.lang(cq.From.ID)
	config := h.config(cq.From.ID)
	return h.edit(ctx, cq, h.message(lang, MessageSettings), settingsMenu(h.tr, config, lang))
}

func (h *Handlers) Menu(ctx *th.Context, u telego.Update) error {
	cq := u.CallbackQuery
	lang := h.lang(cq.From.ID)
	return h.edit(ctx, cq, h.message(lang, MessageMainMenu), mainMenu(h.tr, lang))
}

func (h *Handlers) Settings(ctx *th.Context, u telego.Update) error {
	cq := u.CallbackQuery
	lang := h.lang(cq.From.ID)
	config := h.config(cq.From.ID)
	return h.edit(ctx, cq, h.message(lang, MessageSettings), settingsMenu(h.tr, config, lang))
}

func (h *Handlers) ChooseLang(ctx *th.Context, u telego.Update) error {
	cq := u.CallbackQuery
	return h.edit(ctx, cq, h.message(h.lang(cq.From.ID), MessageChooseLang), langKeyboard(h.tr))
}

func (h *Handlers) Back(ctx *th.Context, u telego.Update) error {
	cq := u.CallbackQuery
	lang := h.lang(cq.From.ID)
	return h.edit(ctx, cq, h.message(h.lang(cq.From.ID), MessageMainMenu), mainMenu(h.tr, lang))
}

func (h *Handlers) Random(ctx *th.Context, u telego.Update) error {
	cq := u.CallbackQuery
	lang := h.lang(cq.From.ID)
	wc := h.wc
	tc := h.tc
	cc := h.cc
	logger := h.logger
	config := h.config(cq.From.ID)

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	loadout := loadout2.GenerateLoadout(wc, tc, cc, config, logger, rng)
	text := formatLoadout(h.tr, lang, h.tr.Translate(loadout, lang))

	return h.edit(ctx, cq, text, mainMenu(h.tr, lang))
}
