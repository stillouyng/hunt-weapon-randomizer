package bot

import (
	"fmt"
	"hunt-showdown/bot_types"
	"hunt-showdown/i18n"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
)

func langKeyboard(tr *i18n.Translator) *telego.InlineKeyboardMarkup {
	var buttons []telego.InlineKeyboardButton
	for _, code := range tr.Languages() {
		buttons = append(buttons, tu.InlineKeyboardButton(tr.LangName(code)).WithCallbackData("lang:"+code))
	}
	return tu.InlineKeyboard(tu.InlineKeyboardRow(buttons...))
}

func mainMenu(tr *i18n.Translator, lang string) *telego.InlineKeyboardMarkup {
	return tu.InlineKeyboard(
		tu.InlineKeyboardRow(
			tu.InlineKeyboardButton(tr.UI(lang, string(MessageRandomButton))).WithCallbackData("menu:random"),
			tu.InlineKeyboardButton(tr.UI(lang, string(MessageSettingsButton))).WithCallbackData("menu:settings"),
		))
}

func settingsMenu(tr *i18n.Translator, config bot_types.UserGenerationConfig, lang string) *telego.InlineKeyboardMarkup {
	qmMessage := fmt.Sprintf("%s %s", checkbox(config.Quartermaster), tr.UI(lang, string(MessageQuarterMasterButton)))
	knifeMessage := fmt.Sprintf("%s %s", checkbox(config.Knife), tr.UI(lang, string(MessageNeededKnifeButton)))
	firstAidMessage := fmt.Sprintf("%s %s", checkbox(config.FirstAid), tr.UI(lang, string(MessageNeededAidButton)))

	return tu.InlineKeyboard(
		tu.InlineKeyboardRow(
			tu.InlineKeyboardButton(tr.UI(lang, string(MessageLanguageButton))).WithCallbackData("settings:lang"),
			tu.InlineKeyboardButton(tr.UI(lang, string(MessageBackButton))).WithCallbackData("settings:back")),
		tu.InlineKeyboardRow(
			tu.InlineKeyboardButton(qmMessage).WithCallbackData("settings:config:quartermaster"),
			tu.InlineKeyboardButton(knifeMessage).WithCallbackData("settings:config:knife_needed"),
			tu.InlineKeyboardButton(firstAidMessage).WithCallbackData("settings:config:aid_needed"),
		),
	)
}
