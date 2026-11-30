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

	AmmoSpitzer   AmmoType = "spitzer"   // nolint:unused
	AmmoExplosive AmmoType = "explosive" // nolint:unused
	AmmoShredder  AmmoType = "shredder"  // nolint:unused

	AmmoDragonBreath AmmoType = "dragon_breath"
	AmmoSlug         AmmoType = "slug"
	AmmoPennyShot    AmmoType = "penny_shot"
	AmmoStarShell    AmmoType = "star_shell"
	AmmoFlechette    AmmoType = "flechette"

	AmmoShotBolt       AmmoType = "shot_bolt"
	AmmoSteelBolt      AmmoType = "steel_bolt"
	AmmoIncendiaryBolt AmmoType = "incendiary_bolt"
	AmmoExplosiveBolt  AmmoType = "explosive_bolt" // nolint:unused

	AmmoDragonBreathCharge AmmoType = "dragon_breath_charge"
	AmmoHarpoon            AmmoType = "harpoon"
	AmmoSteelBall          AmmoType = "steel_ball"
	AmmoWaxedFragCharge    AmmoType = "waxed_frag_charge"

	AmmoConcertinaArrow AmmoType = "concertina_arrow"
	AmmoPoisonArrow     AmmoType = "poison_arrow"
	AmmoFragArrow       AmmoType = "frag_arrow" // nolint:unused

	AmmoChaosBolt  AmmoType = "chaos_bolt"
	AmmoChokeBolt  AmmoType = "choke_bolt"
	AmmoDragonBolt AmmoType = "dragon_bolt"
	AmmoPoisonBolt AmmoType = "poison_bolt"
)
