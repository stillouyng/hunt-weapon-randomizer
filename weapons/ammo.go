package weapons

type AmmoClass string
type AmmoType string

const (
	AmmoClassShell       AmmoClass = "shell"
	AmmoClassCompact     AmmoClass = "compact"
	AmmoClassMedium      AmmoClass = "long"
	AmmoClassLong        AmmoClass = "long"
	AmmoClassLongSpecial AmmoClass = "long_special"
	AmmoClassSpecial     AmmoClass = "special"
	AmmoClassMelee       AmmoClass = "melee"
)

const (
	AmmoRegular AmmoType = "regular"

	AmmoFMJ          AmmoType = "fmj"
	AmmoHighVelocity AmmoType = "high_velocity"
	AmmoPoison       AmmoType = "poison"
	AmmoSubsonic     AmmoType = "subsonic"
	AmmoIncendiary   AmmoType = "incendiary"

	AmmoSpitzer   AmmoType = "spitzer"   // nolint:errcheck
	AmmoExplosive AmmoType = "explosive" // nolint:errcheck
	AmmoShredder  AmmoType = "shredder"  // nolint:errcheck

	AmmoDragonBreath AmmoType = "dragon_breath"
	AmmoSlug         AmmoType = "slug"
	AmmoPennyShot    AmmoType = "penny_shot"
	AmmoStarShell    AmmoType = "star_shell"
	AmmoFlechette    AmmoType = "flechette"

	AmmoShotBolt       AmmoType = "shot_bolt"
	AmmoSteelBolt      AmmoType = "steel_bolt"
	AmmoIncendiaryBolt AmmoType = "incendiary_bolt"
	AmmoExplosiveBolt  AmmoType = "explosive_bolt" // nolint:errcheck

	AmmoDragonBreathCharge AmmoType = "dragon_breath_charge"
	AmmoHarpoon            AmmoType = "harpoon"
	AmmoSteelBall          AmmoType = "steel_ball"
	AmmoWaxedFragCharge    AmmoType = "waxed_frag_charge"

	AmmoConcertinaArrow AmmoType = "concertina_arrow"
	AmmoPoisonArrow     AmmoType = "poison_arrow"

	AmmoChaosBolt  AmmoType = "chaos_bolt"
	AmmoChokeBolt  AmmoType = "choke_bolt"
	AmmoDragonBolt AmmoType = "dragon_bolt"
	AmmoPoisonBolt AmmoType = "poison_bolt"
)
