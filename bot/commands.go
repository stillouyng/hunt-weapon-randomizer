package bot

import (
	"hunt-showdown/i18n"
	"hunt-showdown/randomizer"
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
	bot     *telego.Bot
	tr      *i18n.Translator
	users   UserStore
	catalog weapons.WeaponCatalog
	logger  *slog.Logger
}

func (h *Handlers) lang(userID int64) string {
	if l, ok := h.users.Lang(userID); ok {
		return l
	}
	return h.tr.Default()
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
		h.tr.UI(def, "choose_language"),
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
	return h.edit(ctx, cq, h.tr.UI(code, "main_menu"), mainMenu(h.tr, code))
}

func (h *Handlers) Menu(ctx *th.Context, u telego.Update) error {
	cq := u.CallbackQuery
	lang := h.lang(cq.From.ID)
	return h.edit(ctx, cq, h.tr.UI(lang, "main_menu"), mainMenu(h.tr, lang))
}

func (h *Handlers) Settings(ctx *th.Context, u telego.Update) error {
	cq := u.CallbackQuery
	lang := h.lang(cq.From.ID)
	return h.edit(ctx, cq, h.tr.UI(lang, "settings"), settingsMenu(h.tr, lang))
}

func (h *Handlers) ChooseLang(ctx *th.Context, u telego.Update) error {
	cq := u.CallbackQuery
	return h.edit(ctx, cq, h.tr.UI(h.lang(cq.From.ID), "choose_language"), langKeyboard(h.tr))
}

func (h *Handlers) Back(ctx *th.Context, u telego.Update) error {
	cq := u.CallbackQuery
	lang := h.lang(cq.From.ID)
	return h.edit(ctx, cq, h.tr.UI(h.lang(cq.From.ID), "main_menu"), mainMenu(h.tr, lang))
}

func (h *Handlers) Random(ctx *th.Context, u telego.Update) error {
	cq := u.CallbackQuery
	lang := h.lang(cq.From.ID)
	catalog := h.catalog
	logger := h.logger
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	loadout := randomizer.GenerateLoadout(catalog, logger, rng)
	text := formatLoadout(h.tr, lang, h.tr.Translate(loadout, lang))

	return h.edit(ctx, cq, text, mainMenu(h.tr, lang))
}
