package bot

import (
	"fmt"
	"hunt-showdown/i18n"
	"strings"
)

func formatTitle(presetType string, presetName string, m i18n.LocalizedMeta) string {
	var b strings.Builder
	_, _ = fmt.Fprintf(&b, "%s: <b>%s</b>\n", presetType, m.Type)
	_, _ = fmt.Fprintf(&b, "%s: <b>%s</b>\n\n", presetName, m.Name)
	return b.String()
}

func formatGun(title string, g i18n.LocalizedGun) string {
	var b strings.Builder
	_, _ = fmt.Fprintf(&b, "%s: <b>%s</b> (%s)\n", title, g.Gun, g.Family)
	for _, a := range g.Ammo {
		_, _ = fmt.Fprintf(&b, " • %s – %s\n", a.Class, a.Type)
	}
	return b.String()
}

func formatTools(title string, t []i18n.LocalizedTool) string {
	var b strings.Builder
	_, _ = fmt.Fprintf(&b, "%s:\n", title)
	for _, i := range t {
		categories := strings.Join(i.Category, ", ")
		_, _ = fmt.Fprintf(&b, " • <b>%s</b> (%s)\n", i.Tool, categories)
	}
	return b.String()
}

func formatConsumables(title string, t []i18n.LocalizedConsumable) string {
	var b strings.Builder
	_, _ = fmt.Fprintf(&b, "%s:\n", title)
	for _, c := range t {
		_, _ = fmt.Fprintf(&b, " • <b>%s</b> (%s)\n", c.Consumable, c.Category)
	}
	return b.String()
}

func formatLoadout(tr *i18n.Translator, lang string, l i18n.LocalizedLoadout) string {
	msg := formatTitle(tr.UI(lang, string(MessagePresetType)), tr.UI(lang, string(MessagePresetName)), l.Meta) + "\n"
	if l.Primary.Gun != "" {
		msg = msg + formatGun(tr.UI(lang, string(MessagePrimary)), l.Primary) + "\n"
	}
	if l.Secondary.Gun != "" {
		msg = msg + formatGun(tr.UI(lang, string(MessageSecondary)), l.Secondary) + "\n"
	}
	msg = msg + formatTools(
		tr.UI(lang, string(MessageTools)), l.Tools,
	) + "\n" + formatConsumables(
		tr.UI(lang, string(MessageConsumables)), l.Consumables,
	)
	return msg
}
