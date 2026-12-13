package entity

// Keyword is one die-face keyword from the closed Slice & Dice set that Wulfaz
// ships (spec Q, D8). Behavior lives in internal/resolve; this file holds the
// declarative metadata table (D12).
type Keyword int

// The keywords, in the spec's membership order. KeywordInvalid is the zero
// value and never appears on a face.
const (
	KeywordInvalid Keyword = iota
	KeywordDamage
	KeywordShield
	KeywordHeal
	KeywordCleave
	KeywordDescend
	KeywordHeavy
	KeywordEliminate
	KeywordEngage
	KeywordCruel
	KeywordPristine
	KeywordDeathwish
	KeywordSteel
	KeywordBloodlust
	KeywordDefy
	KeywordCharged
	KeywordEra
	KeywordPain
	KeywordSelfHeal
	KeywordSelfShield
	KeywordManaGain
	KeywordDeath
	KeywordGrowth
	KeywordDecay
	KeywordGroooooowth
	KeywordSingleUse
	KeywordRampage
	KeywordRescue
	KeywordGuilt
	KeywordRepel
	KeywordSticky
	KeywordStasis
	KeywordMandatory
	KeywordPair
	KeywordTrio
	KeywordChain
	KeywordInspired
	KeywordFocus
	KeywordEcho
	KeywordCopycat
	KeywordCantrip
	KeywordDoubleUse
	KeywordQuadUse
	KeywordFierce
	KeywordPoison
	KeywordRegen
	KeywordVulnerable
	KeywordWeaken
	KeywordBoost
	KeywordSmith
	KeywordPermaBoost
	KeywordPetrify
	KeywordVitality
	KeywordCleanse
	KeywordSelfCleanse
	KeywordExert
	KeywordDuplicate
	KeywordInflictPain
	KeywordInflictExert
	KeywordInflictSingleUse
	KeywordInflictDeath
	KeywordPlague
	keywordCount
)

// KeywordClass is a keyword's place in the pip pipeline (Ref §4.1).
type KeywordClass int

// Keyword classes.
const (
	ClassInvalid KeywordClass = iota
	ClassEffect               // not a pip modifier
	ClassUser                 // step 4: reads the user, frozen at action start
	ClassTarget               // step 5: reads each target, live per hit
	ClassCopy                 // step 2: copies keywords onto the face
	ClassRewrite              // step 3: rewrites the face's pips
)

// Fit says which faces a keyword may be authored on.
type Fit int

// Fit shapes (oracle 2026-12-13, item 5).
const (
	FitInvalid           Fit = iota
	FitTargetedPips          // damage, shield, heal
	FitChosenTarget          // damage, shield, heal
	FitPips                  // any non-blank face
	FitNonBlank              // any non-blank face
	FitNonBlankEffect        // damage, shield, heal: not mana, not blank
	FitAllyTargetedPips      // shield, heal
	FitAny                   // every face, blank included
	FitEnemyTargetedPips     // damage only
)

// Stage is a bitset naming the resolve switches a keyword takes part in.
type Stage uint16

// Stages.
const (
	StageTargeting Stage = 1 << iota // who a face may or does hit
	StagePips                        // computed pips
	StageHit                         // per-target effects
	StageSelf                        // effects on the user
	StageAfterUse                    // side changes and death after use
	StageDeath                       // the death loop
	StageDice                        // die state: locking, readying, end of turn
	StageSides                       // side-change layers
	StageCopy                        // copy-type keywords (Ref §4.1 step 2)
	StageRewrite                     // pip rewriters (Ref §4.1 step 3)
)

// KeywordInfo is one row of the metadata table.
type KeywordInfo struct {
	ID     string
	Class  KeywordClass
	Fit    Fit
	Stages Stage
}

var keywordTable = [keywordCount]KeywordInfo{
	KeywordDamage:      {"damage", ClassEffect, FitTargetedPips, StageHit},
	KeywordShield:      {"shield", ClassEffect, FitTargetedPips, StageHit},
	KeywordHeal:        {"heal", ClassEffect, FitTargetedPips, StageHit},
	KeywordCleave:      {"cleave", ClassEffect, FitChosenTarget, StageTargeting},
	KeywordDescend:     {"descend", ClassEffect, FitChosenTarget, StageTargeting},
	KeywordHeavy:       {"heavy", ClassEffect, FitChosenTarget, StageTargeting},
	KeywordEliminate:   {"eliminate", ClassEffect, FitChosenTarget, StageTargeting},
	KeywordEngage:      {"engage", ClassTarget, FitTargetedPips, StagePips},
	KeywordCruel:       {"cruel", ClassTarget, FitTargetedPips, StagePips},
	KeywordPristine:    {"pristine", ClassUser, FitPips, StagePips},
	KeywordDeathwish:   {"deathwish", ClassUser, FitPips, StagePips},
	KeywordSteel:       {"steel", ClassUser, FitPips, StagePips},
	KeywordBloodlust:   {"bloodlust", ClassUser, FitPips, StagePips},
	KeywordDefy:        {"defy", ClassUser, FitPips, StagePips},
	KeywordCharged:     {"charged", ClassUser, FitPips, StagePips},
	KeywordEra:         {"era", ClassUser, FitPips, StagePips},
	KeywordPain:        {"pain", ClassEffect, FitPips, StageSelf},
	KeywordSelfHeal:    {"self_heal", ClassEffect, FitPips, StageSelf},
	KeywordSelfShield:  {"self_shield", ClassEffect, FitPips, StageSelf},
	KeywordManaGain:    {"mana_gain", ClassEffect, FitPips, StageSelf},
	KeywordDeath:       {"death", ClassEffect, FitNonBlank, StageAfterUse | StageDeath},
	KeywordGrowth:      {"growth", ClassEffect, FitPips, StageAfterUse | StageSides},
	KeywordDecay:       {"decay", ClassEffect, FitPips, StageAfterUse | StageSides},
	KeywordGroooooowth: {"groooooowth", ClassEffect, FitNonBlank, StageAfterUse | StageSides},
	KeywordSingleUse:   {"single_use", ClassEffect, FitNonBlank, StageAfterUse | StageSides},
	KeywordRampage:     {"rampage", ClassEffect, FitNonBlankEffect, StageDeath | StageDice},
	KeywordRescue:      {"rescue", ClassEffect, FitNonBlankEffect, StageDice},
	KeywordGuilt:       {"guilt", ClassEffect, FitNonBlankEffect, StageDeath},
	KeywordRepel:       {"repel", ClassEffect, FitAllyTargetedPips, StageHit},
	KeywordSticky:      {"sticky", ClassEffect, FitAny, StageDice},
	KeywordStasis:      {"stasis", ClassEffect, FitAny, StageSides},
	KeywordMandatory:   {"mandatory", ClassEffect, FitNonBlank, StageDice},
	KeywordPair:        {"pair", ClassUser, FitPips, StagePips},
	KeywordTrio:        {"trio", ClassUser, FitPips, StagePips},
	KeywordChain:       {"chain", ClassUser, FitPips, StagePips},
	KeywordInspired:    {"inspired", ClassUser, FitPips, StagePips},
	KeywordFocus:       {"focus", ClassTarget, FitTargetedPips, StagePips},
	KeywordEcho:        {"echo", ClassRewrite, FitPips, StageRewrite},
	KeywordCopycat:     {"copycat", ClassCopy, FitNonBlank, StageCopy},
	KeywordCantrip:     {"cantrip", ClassEffect, FitNonBlank, StageDice},
	KeywordDoubleUse:   {"double_use", ClassEffect, FitNonBlank, StageDice},
	KeywordQuadUse:     {"quad_use", ClassEffect, FitNonBlank, StageDice},
	KeywordFierce:      {"fierce", ClassEffect, FitEnemyTargetedPips, StageHit},
	// Q4 (oracle 2026-12-13, item 1): the side, not the keyword, picks the team.
	KeywordPoison:           {"poison", ClassEffect, FitTargetedPips, StageHit},
	KeywordRegen:            {"regen", ClassEffect, FitTargetedPips, StageHit},
	KeywordVulnerable:       {"vulnerable", ClassEffect, FitTargetedPips, StageHit},
	KeywordWeaken:           {"weaken", ClassEffect, FitTargetedPips, StageHit},
	KeywordBoost:            {"boost", ClassEffect, FitTargetedPips, StageHit},
	KeywordSmith:            {"smith", ClassEffect, FitTargetedPips, StageHit},
	KeywordPermaBoost:       {"perma_boost", ClassEffect, FitTargetedPips, StageHit},
	KeywordPetrify:          {"petrify", ClassEffect, FitTargetedPips, StageHit},
	KeywordVitality:         {"vitality", ClassEffect, FitTargetedPips, StageHit},
	KeywordCleanse:          {"cleanse", ClassEffect, FitTargetedPips, StageHit},
	KeywordSelfCleanse:      {"self_cleanse", ClassEffect, FitPips, StageSelf},
	KeywordExert:            {"exert", ClassEffect, FitNonBlank, StageAfterUse | StageSides},
	KeywordDuplicate:        {"duplicate", ClassEffect, FitNonBlank, StageSides},
	KeywordInflictPain:      {"inflict_pain", ClassEffect, FitChosenTarget, StageHit},
	KeywordInflictExert:     {"inflict_exert", ClassEffect, FitChosenTarget, StageHit},
	KeywordInflictSingleUse: {"inflict_single_use", ClassEffect, FitChosenTarget, StageHit},
	KeywordInflictDeath:     {"inflict_death", ClassEffect, FitChosenTarget, StageHit},
	KeywordPlague:           {"plague", ClassUser, FitPips, StagePips},
}

// Info returns k's metadata row. An out-of-range keyword returns the zero row.
func (k Keyword) Info() KeywordInfo {
	if k <= KeywordInvalid || k >= keywordCount {
		return KeywordInfo{}
	}
	return keywordTable[k]
}

// ID returns k's data id, as authored in KDL ("self_heal").
func (k Keyword) ID() string { return k.Info().ID }

// String returns k's data id.
func (k Keyword) String() string { return k.ID() }

// ParseKeyword returns the keyword whose data id is id. Ids are case-sensitive.
func ParseKeyword(id string) (Keyword, bool) {
	if id == "" {
		return KeywordInvalid, false
	}
	for k := KeywordInvalid + 1; k < keywordCount; k++ {
		if keywordTable[k].ID == id {
			return k, true
		}
	}
	return KeywordInvalid, false
}

// AllKeywords returns every keyword in membership order.
func AllKeywords() []Keyword {
	out := make([]Keyword, 0, keywordCount-1)
	for k := KeywordInvalid + 1; k < keywordCount; k++ {
		out = append(out, k)
	}
	return out
}

// Inflicted returns the keyword that inflict keyword k adds to every side of
// its target for a turn (Ref §8.2). ok is false for any other keyword.
func (k Keyword) Inflicted() (Keyword, bool) {
	added, ok := inflicted[k]
	return added, ok
}

var inflicted = map[Keyword]Keyword{
	KeywordInflictPain:      KeywordPain,
	KeywordInflictExert:     KeywordExert,
	KeywordInflictSingleUse: KeywordSingleUse,
	KeywordInflictDeath:     KeywordDeath,
}

// Priority is the slot of a keyword added to a face by a copy (Ref §4.1,
// oracle 7): effect and copy keywords first, then user and rewrite keywords,
// then target conditions. An added keyword goes before the face's first
// keyword of a higher priority.
func (k Keyword) Priority() int {
	switch k.Info().Class {
	case ClassUser, ClassRewrite:
		return 1
	case ClassTarget:
		return 2
	case ClassInvalid, ClassEffect, ClassCopy:
		return 0
	}
	return 0
}

// Fits reports whether k may be authored on a face of type t.
func (k Keyword) Fits(t DieType) bool {
	effect := t == DieDamage || t == DieShield || t == DieHeal
	switch k.Info().Fit {
	case FitTargetedPips, FitChosenTarget, FitNonBlankEffect:
		return effect
	case FitPips, FitNonBlank:
		return effect || t == DieMana
	case FitAllyTargetedPips:
		return t == DieShield || t == DieHeal
	case FitEnemyTargetedPips:
		return t == DieDamage
	case FitAny:
		return effect || t == DieMana || t == DieBlank
	case FitInvalid:
		return false
	}
	return false
}
