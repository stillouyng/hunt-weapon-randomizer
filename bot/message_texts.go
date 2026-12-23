package bot

type MessageText string

const (
	MessageMainMenu            MessageText = "main_menu"
	MessageSettings            MessageText = "settings"
	MessageChooseLang          MessageText = "choose_language"
	MessagePrimary             MessageText = "primary"
	MessageSecondary           MessageText = "secondary"
	MessageTools               MessageText = "tools"
	MessageConsumables         MessageText = "consumables"
	MessageRandomButton        MessageText = "random_button"
	MessageSettingsButton      MessageText = "settings_button"
	MessageLanguageButton      MessageText = "language_button"
	MessageQuarterMasterButton MessageText = "quartermaster_button"
	MessageNeededKnifeButton   MessageText = "needed_knife_button"
	MessageNeededAidButton     MessageText = "needed_aid_button"
	MessageBackButton          MessageText = "back_button"
	MessagePresetType          MessageText = "preset_type"
	MessagePresetName          MessageText = "preset_name"
)

// MessageTextsList
// All MessageText should be there for tests.
var MessageTextsList = []MessageText{
	MessageMainMenu,
	MessageSettings,
	MessageChooseLang,
	MessagePrimary,
	MessageSecondary,
	MessageRandomButton,
	MessageSettingsButton,
	MessageLanguageButton,
	MessageBackButton,
}
