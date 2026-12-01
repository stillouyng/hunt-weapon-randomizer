package bot

import (
	"fmt"
	"hunt-showdown/i18n"
	"strings"
)

func formatGun(title string, g i18n.LocalizedGun) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s (%s)\n", title, g.Gun, g.Family) // nolint: unhandled
	for _, a := range g.Ammo {
		fmt.Fprintf(&b, " • %s – %s\n", a.Class, a.Type) // nolint: unhandled
	}
	return b.String()
}

func formatLoadout(tr *i18n.Translator, lang string, l i18n.LocalizedLoadout) string {
	return formatGun(tr.UI(lang, "primary"), l.Primary) + "\n" + formatGun(tr.UI(lang, "secondary"), l.Secondary)
}
