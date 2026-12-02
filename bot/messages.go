package bot

import (
	"fmt"
	"hunt-showdown/i18n"
	"strings"
)

func formatGun(title string, g i18n.LocalizedGun) string {
	var b strings.Builder
	_, _ = fmt.Fprintf(&b, "%s: <b>%s</b> (%s)\n", title, g.Gun, g.Family)
	for _, a := range g.Ammo {
		_, _ = fmt.Fprintf(&b, " • %s – %s\n", a.Class, a.Type)
	}
	return b.String()
}

func formatLoadout(tr *i18n.Translator, lang string, l i18n.LocalizedLoadout) string {
	return formatGun(tr.UI(lang, string(MessagePrimary)), l.Primary) + "\n" + formatGun(tr.UI(lang, string(MessageSecondary)), l.Secondary)
}
