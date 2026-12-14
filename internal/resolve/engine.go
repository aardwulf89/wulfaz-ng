package resolve

import (
	"maps"
	"slices"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// The engine (spec Q, D7, D13): Resolve turns an action into events, and
// Apply folds events into the combat. Both are pure. Every player die,
// enemy die and spell resolves here, so the effect math lives in one place.

// Resolve returns the events action has on combat, in the order of Ref §8.1.
// It does no validation: Update checks the action before it asks for a
// resolve. The face is the source's current effective face, fired or not.
// A dead source, an unknown spell or an action with no target resolves to
// no events. A blank face or one of 0 or fewer pips is record-only: its
// one EventDieUsed (oracle 2026-12-13 item 8).
func Resolve(combat model.CombatModel, action model.Action) []model.Event {
	return resolveAction(combat, action, 0)
}

// resolveAction is Resolve at a projection depth: 0 for a real action, 1
// inside Project, where deathwish, defy and rescue don't nest.
func resolveAction(combat model.CombatModel, action model.Action, depth int) []model.Event {
	if action.TargetUnitID == "" {
		return nil // an enemy whose target map has no entry for its face
	}
	r, ok := newActionRun(combat, action, depth)
	if !ok {
		return nil
	}
	r.recordUse()
	if r.recordOnly {
		return r.events
	}
	r.duplicate()
	r.selfEffects()
	r.hitAll()
	r.selfCosts()
	r.afterUse()
	r.deathLoop()
	r.ready()
	return r.events
}

// actionRun is one action in progress. start is the combat before the
// action; work is start with every event so far applied, so later steps read
// live state (Ref §11).
type actionRun struct {
	start, work  model.CombatModel
	action       model.Action
	source       string // "" for a spell
	face         entity.DieFace
	stasis       bool // the rolled face carries stasis: no side changes
	pips         int  // frozen at the start of the action
	self         int  // the self amount, all-targets rule applied
	hits         []string
	aliveAtStart map[string]bool
	died         map[string]bool
	depth        int
	// recordOnly: a die whose side is blank or at 0 or fewer pips does
	// nothing but enter the history (oracle 2026-12-13, item 8).
	recordOnly bool
	history    []model.DieUse // the history as the action started
	events     []model.Event
}

// newActionRun freezes the action's face, pips, hits and self amount. It
// reports false for an inert action (no events at all); a record-only one
// runs with recordOnly set.
func newActionRun(combat model.CombatModel, action model.Action, depth int) (*actionRun, bool) {
	r := &actionRun{start: combat, work: combat, action: action, source: action.SourceUnitID, depth: depth, history: combat.History}
	switch action.Spell {
	case "":
		if !aliveIn(combat, r.source) {
			return nil, false // inert (Ref §20)
		}
		r.face, r.pips = currentPips(combat, r.source, depth)
		rd := combat.RolledDice[r.source]
		if rd.FaceIndex >= 0 && rd.FaceIndex < len(rd.Faces) {
			r.stasis = rd.Faces[rd.FaceIndex].Has(entity.KeywordStasis)
		}
	case model.SpellBurst:
		r.face = entity.DieFace{Type: entity.DieShield, Value: model.BurstValue}
		if combat.IsEnemyUnit(action.TargetUnitID) {
			r.face.Type = entity.DieDamage
		}
		r.pips = model.BurstValue
	default:
		return nil, false
	}
	if r.face.Type == entity.DieBlank || r.pips <= 0 {
		if action.Spell != "" {
			return nil, false
		}
		r.recordOnly = true
		return r, true
	}
	if r.face.Type != entity.DieMana {
		r.hits = hitTargets(combat, action)
	}
	r.aliveAtStart = map[string]bool{}
	for _, u := range slices.Concat(combat.PlayerUnits, combat.EnemyUnits) {
		r.aliveAtStart[u.ID] = u.IsAlive()
	}
	r.died = map[string]bool{}
	r.self = r.selfAmount()
	return r, true
}

// selfAmount is the frozen pips with each target-condition multiplier that
// holds for every hit unit in its pre-action state (quirk Q2).
func (r *actionRun) selfAmount() int {
	v := r.pips
	if len(r.hits) == 0 {
		return v
	}
	for _, k := range r.face.Keywords {
		all := true
		for _, id := range r.hits {
			u, _ := findUnit(r.start, id)
			all = all && r.aliveAtStart[id] && targetCondition(k, u, r.history)
		}
		if all {
			v = clampPips(v * 2)
		}
	}
	return v
}

// emit records ev and folds it into the working combat.
func (r *actionRun) emit(ev model.Event) {
	r.events = append(r.events, ev)
	r.work = Apply(r.work, []model.Event{ev})
	if ev.Kind == model.EventDied {
		r.died[ev.TargetUnitID] = true
	}
}

// recordUse adds a die use to the history (Ref §1.3): the side as it stood
// before the use, and its chosen target, "" for an untargeted mana face. A
// spell is not a die use (oracle 8).
func (r *actionRun) recordUse() {
	if r.action.Spell != "" {
		return
	}
	target := r.action.TargetUnitID
	if r.face.Type == entity.DieMana {
		target = ""
	}
	r.emit(model.Event{
		Kind:           model.EventDieUsed,
		TargetUnitID:   r.source,
		Value:          r.pips,
		Face:           r.start.RolledDice[r.source].FaceIndex,
		Keywords:       slices.Clone(r.face.Keywords),
		ChosenTargetID: target,
	})
}

// duplicate makes every living unit of the source's team, the source
// included, copy the used side for a turn (Ref §9, oracle 13; Q4 ruling 3
// as amended by the final review: duplicateCopy).
func (r *actionRun) duplicate() {
	if r.source == "" || !r.face.Has(entity.KeywordDuplicate) {
		return
	}
	team := r.start.PlayerUnits
	if r.start.IsEnemyUnit(r.source) {
		team = r.start.EnemyUnits
	}
	cp := duplicateCopy(r.start, r.source)
	for _, u := range team {
		if !u.IsAlive() {
			continue
		}
		f := cp
		f.Keywords = slices.Clone(f.Keywords)
		r.emit(model.Event{Kind: model.EventStatusGained, TargetUnitID: u.ID, Status: model.StatusDuplicate, CopyFace: f})
	}
}

// selfEffects is Ref §8.1 step 3: self cleanse, self shield and mana gain
// in keyword order, then a mana face's own effect.
func (r *actionRun) selfEffects() {
	for _, k := range r.face.Keywords {
		switch k {
		case entity.KeywordSelfCleanse:
			r.emit(model.Event{Kind: model.EventCleansed, TargetUnitID: r.source, Value: r.self})
		case entity.KeywordSelfShield:
			r.emit(model.Event{Kind: model.EventShielded, TargetUnitID: r.source, Value: r.self})
		case entity.KeywordManaGain:
			r.emit(model.Event{Kind: model.EventManaGained, TargetUnitID: r.source, Value: r.self})
		case entity.KeywordInvalid, entity.KeywordDamage, entity.KeywordShield, entity.KeywordHeal,
			entity.KeywordCleave, entity.KeywordDescend, entity.KeywordHeavy, entity.KeywordEliminate,
			entity.KeywordEngage, entity.KeywordCruel, entity.KeywordPristine, entity.KeywordDeathwish,
			entity.KeywordSteel, entity.KeywordBloodlust, entity.KeywordDefy, entity.KeywordCharged,
			entity.KeywordEra, entity.KeywordPain, entity.KeywordSelfHeal, entity.KeywordDeath,
			entity.KeywordGrowth, entity.KeywordDecay, entity.KeywordGroooooowth, entity.KeywordSingleUse,
			entity.KeywordRampage, entity.KeywordRescue, entity.KeywordGuilt, entity.KeywordRepel,
			entity.KeywordSticky, entity.KeywordStasis, entity.KeywordMandatory,
			entity.KeywordPair, entity.KeywordTrio, entity.KeywordChain, entity.KeywordInspired, entity.KeywordFocus,
			entity.KeywordEcho, entity.KeywordCopycat, entity.KeywordCantrip, entity.KeywordDoubleUse, entity.KeywordQuadUse,
			entity.KeywordFierce,
			entity.KeywordPoison, entity.KeywordRegen, entity.KeywordVulnerable, entity.KeywordWeaken, entity.KeywordBoost, entity.KeywordSmith, entity.KeywordPermaBoost, entity.KeywordPetrify, entity.KeywordVitality, entity.KeywordCleanse, entity.KeywordExert, entity.KeywordDuplicate, entity.KeywordInflictPain, entity.KeywordInflictExert, entity.KeywordInflictSingleUse, entity.KeywordInflictDeath, entity.KeywordPlague:
		}
	}
	if r.face.Type == entity.DieMana {
		r.emit(model.Event{Kind: model.EventManaGained, TargetUnitID: r.source, Value: r.pips})
	}
}

// hitAll is Ref §8.1 step 7: each hit unit in order takes the base effect,
// then its keyword effects. A unit dead at the start of the action takes
// nothing; a hit whose live value is 0 or less does nothing.
func (r *actionRun) hitAll() {
	for _, id := range r.hits {
		if !r.aliveAtStart[id] {
			continue
		}
		u, ok := findUnit(r.work, id)
		if !ok {
			continue
		}
		value := targetMultiplied(r.pips, r.face, u, r.history)
		if value <= 0 {
			continue
		}
		r.effect(r.face.Type, id, value)
		for _, k := range r.face.Keywords {
			switch k {
			case entity.KeywordDamage:
				r.effect(entity.DieDamage, id, value)
			case entity.KeywordShield:
				r.effect(entity.DieShield, id, value)
			case entity.KeywordHeal:
				r.effect(entity.DieHeal, id, value)
			case entity.KeywordRepel:
				r.repel(id, value)
			case entity.KeywordVitality:
				r.emit(model.Event{Kind: model.EventMaxHealthGained, TargetUnitID: id, Value: value})
			case entity.KeywordCleanse:
				r.emit(model.Event{Kind: model.EventCleansed, TargetUnitID: id, Value: value})
			case entity.KeywordPoison, entity.KeywordRegen, entity.KeywordVulnerable, entity.KeywordWeaken,
				entity.KeywordBoost, entity.KeywordSmith, entity.KeywordPermaBoost, entity.KeywordPetrify,
				entity.KeywordInflictPain, entity.KeywordInflictExert, entity.KeywordInflictSingleUse, entity.KeywordInflictDeath:
				r.placeStatus(k, id, value)
			case entity.KeywordInvalid, entity.KeywordCleave, entity.KeywordDescend, entity.KeywordHeavy,
				entity.KeywordEliminate, entity.KeywordEngage, entity.KeywordCruel, entity.KeywordPristine,
				entity.KeywordDeathwish, entity.KeywordSteel, entity.KeywordBloodlust, entity.KeywordDefy,
				entity.KeywordCharged, entity.KeywordEra, entity.KeywordPain, entity.KeywordSelfHeal,
				entity.KeywordSelfShield, entity.KeywordManaGain, entity.KeywordDeath, entity.KeywordGrowth,
				entity.KeywordDecay, entity.KeywordGroooooowth, entity.KeywordSingleUse, entity.KeywordRampage,
				entity.KeywordRescue, entity.KeywordGuilt, entity.KeywordSticky, entity.KeywordStasis,
				entity.KeywordMandatory,
				entity.KeywordPair, entity.KeywordTrio, entity.KeywordChain, entity.KeywordInspired, entity.KeywordFocus,
				entity.KeywordEcho, entity.KeywordCopycat, entity.KeywordCantrip, entity.KeywordDoubleUse, entity.KeywordQuadUse,
				entity.KeywordFierce,
				entity.KeywordSelfCleanse, entity.KeywordExert, entity.KeywordDuplicate, entity.KeywordPlague:
			}
		}
		if r.face.Has(entity.KeywordFierce) {
			r.fierce(id, value)
		}
	}
}

// statusOf maps a status keyword to the status it places.
var statusOf = map[entity.Keyword]model.StatusKind{
	entity.KeywordPoison:           model.StatusPoison,
	entity.KeywordRegen:            model.StatusRegen,
	entity.KeywordVulnerable:       model.StatusVulnerable,
	entity.KeywordWeaken:           model.StatusWeaken,
	entity.KeywordBoost:            model.StatusBoost,
	entity.KeywordSmith:            model.StatusSmith,
	entity.KeywordPermaBoost:       model.StatusPermaBoost,
	entity.KeywordPetrify:          model.StatusPetrify,
	entity.KeywordInflictPain:      model.StatusInflictPain,
	entity.KeywordInflictExert:     model.StatusInflictExert,
	entity.KeywordInflictSingleUse: model.StatusInflictSingleUse,
	entity.KeywordInflictDeath:     model.StatusInflictDeath,
}

// placeStatus has keyword k place its status on id, worth value (oracle
// 2026-12-13, items 2, 3, 6). A monster's die skips the first tick of a
// timed debuff or buff it puts on a hero; vulnerable never skips (quirk Q3).
// The inflicts carry no value.
func (r *actionRun) placeStatus(k entity.Keyword, id string, value int) {
	st := statusOf[k]
	ev := model.Event{Kind: model.EventStatusGained, TargetUnitID: id, Status: st, Value: value}
	switch st {
	case model.StatusWeaken, model.StatusBoost, model.StatusSmith:
		ev.SkipTick = r.monsterOnHero(id)
	case model.StatusInflictPain, model.StatusInflictExert, model.StatusInflictSingleUse, model.StatusInflictDeath:
		ev.SkipTick = r.monsterOnHero(id)
		ev.Value = 0
	case model.StatusInvalid, model.StatusPoison, model.StatusRegen, model.StatusVulnerable, model.StatusPermaBoost,
		model.StatusPetrify, model.StatusExert, model.StatusDuplicate:
	}
	ev.Blocked = withheld(r.work.Statuses[id], ev)
	r.emit(ev)
}

// monsterOnHero reports whether this action is a monster's die on hero id.
func (r *actionRun) monsterOnHero(id string) bool {
	return r.start.IsEnemyUnit(r.source) && r.start.IsPlayerUnit(id)
}

// fierce makes unit id flee if it is still in the line and its live health
// is above 0 and at most value, its own hit value (oracle 19, 20). The check
// reads health, not the damage dealt: shields don't save it. A unit at 0 or
// less dies instead. A flee is not a kill (Ref §14).
func (r *actionRun) fierce(id string, value int) {
	u, ok := findUnit(r.work, id)
	if !ok {
		return
	}
	if hp := health(u); hp > 0 && hp <= value {
		r.emit(model.Event{Kind: model.EventFled, TargetUnitID: id})
	}
}

// repel deals value to every living enemy whose queued action's hit list
// includes ally id, in line order; their shields absorb it (oracle item 6).
// Only a hero's side repels: heroes queue no actions to repel.
func (r *actionRun) repel(id string, value int) {
	if !r.start.IsPlayerUnit(r.source) {
		return
	}
	for _, e := range r.work.EnemyUnits {
		if !e.IsAlive() || r.work.RolledDice[e.ID].Fired {
			continue
		}
		// Only an attack that would hit: a committed side gone blank or to
		// 0 pips does nothing (oracle 2026-12-13 item 8), so it is repelled
		// by nothing (Q4 final review).
		if f, pips := currentPips(r.work, e.ID, r.depth); (f.Type != entity.DieDamage && !f.Has(entity.KeywordDamage)) || pips <= 0 {
			continue
		}
		if slices.Contains(hitTargets(r.work, EnemyAction(r.work, e.ID)), id) {
			r.damage(e.ID, value, true)
		}
	}
}

// effect emits one effect of type t worth value on id.
func (r *actionRun) effect(t entity.DieType, id string, value int) {
	switch t {
	case entity.DieDamage:
		r.damage(id, value, true)
	case entity.DieShield:
		r.emit(model.Event{Kind: model.EventShielded, TargetUnitID: id, Value: value})
	case entity.DieHeal:
		r.emit(model.Event{Kind: model.EventHealed, TargetUnitID: id, Value: value})
	case entity.DieBlank, entity.DieMana:
	}
}

// damage emits value damage on id through the damage order (Ref §12).
// Shields and vulnerable are live; the other steps are reserved
// pass-throughs for systems that don't exist yet (D15). Vulnerable adds the
// target's total to a hit that gets past its shields (oracle 9); pain passes
// vulnerable false.
func (r *actionRun) damage(id string, value int, vulnerable bool) {
	// dodge: reserved (needs dodge traits).
	// redirect: reserved (needs redirect traits).
	// damage immunity: reserved (needs immunity traits).
	absorbed := 0
	if s := shieldsOf(r.work, id); s > 0 {
		absorbed = min(value, s)
	}
	// armour-style modifiers: reserved (needs armour traits).
	if vulnerable && value > absorbed {
		// The target's vulnerable as the action began: what this side
		// places doesn't count for its own hits (Ref §8.2).
		value += r.start.Statuses[id].Total(model.StatusVulnerable)
	}
	// death prevention: reserved (needs undying and similar traits).
	r.emit(model.Event{Kind: model.EventDamaged, TargetUnitID: id, Value: value, ShieldAbsorbed: absorbed})
}

// selfCosts is Ref §8.1 steps 9 and 10: pain, then self heal.
func (r *actionRun) selfCosts() {
	if r.face.Has(entity.KeywordPain) {
		r.damage(r.source, r.self, false)
	}
	if r.face.Has(entity.KeywordSelfHeal) {
		r.emit(model.Event{Kind: model.EventHealed, TargetUnitID: r.source, Value: r.self})
	}
}

// afterUse is Ref §8.1 step 11: side changes in keyword order (none on a
// stasis side), then the death keyword.
func (r *actionRun) afterUse() {
	if r.source == "" {
		return
	}
	idx := r.start.RolledDice[r.source].FaceIndex
	for _, k := range r.face.Keywords {
		if r.stasis {
			break
		}
		switch k {
		case entity.KeywordGrowth:
			r.emit(model.Event{Kind: model.EventPipsChanged, TargetUnitID: r.source, Face: idx, Value: 1})
		case entity.KeywordDecay:
			r.emit(model.Event{Kind: model.EventPipsChanged, TargetUnitID: r.source, Face: idx, Value: -1})
		case entity.KeywordGroooooowth:
			r.emit(model.Event{Kind: model.EventPipsChanged, TargetUnitID: r.source, Face: model.AllFaces, Value: 1})
		case entity.KeywordSingleUse:
			r.emit(model.Event{Kind: model.EventSideBlanked, TargetUnitID: r.source, Face: idx})
		case entity.KeywordInvalid, entity.KeywordDamage, entity.KeywordShield, entity.KeywordHeal,
			entity.KeywordCleave, entity.KeywordDescend, entity.KeywordHeavy, entity.KeywordEliminate,
			entity.KeywordEngage, entity.KeywordCruel, entity.KeywordPristine, entity.KeywordDeathwish,
			entity.KeywordSteel, entity.KeywordBloodlust, entity.KeywordDefy, entity.KeywordCharged,
			entity.KeywordEra, entity.KeywordPain, entity.KeywordSelfHeal, entity.KeywordSelfShield,
			entity.KeywordManaGain, entity.KeywordDeath, entity.KeywordRampage, entity.KeywordRescue,
			entity.KeywordGuilt, entity.KeywordRepel, entity.KeywordSticky, entity.KeywordStasis,
			entity.KeywordMandatory,
			entity.KeywordPair, entity.KeywordTrio, entity.KeywordChain, entity.KeywordInspired, entity.KeywordFocus,
			entity.KeywordEcho, entity.KeywordCopycat, entity.KeywordCantrip, entity.KeywordDoubleUse, entity.KeywordQuadUse,
			entity.KeywordFierce,
			entity.KeywordPoison, entity.KeywordRegen, entity.KeywordVulnerable, entity.KeywordWeaken, entity.KeywordBoost, entity.KeywordSmith, entity.KeywordPermaBoost, entity.KeywordPetrify, entity.KeywordVitality, entity.KeywordCleanse, entity.KeywordSelfCleanse, entity.KeywordExert, entity.KeywordDuplicate, entity.KeywordInflictPain, entity.KeywordInflictExert, entity.KeywordInflictSingleUse, entity.KeywordInflictDeath, entity.KeywordPlague:
		}
	}
	if r.face.Has(entity.KeywordExert) {
		// A stasis side keeps its own faces, but the rest still blank
		// (oracle 12); self-exert skips its first tick (Ref §20).
		r.emit(model.Event{Kind: model.EventStatusGained, TargetUnitID: r.source, Status: model.StatusExert, SkipTick: true})
	}
	if r.face.Has(entity.KeywordDeath) {
		r.emit(model.Event{Kind: model.EventDied, TargetUnitID: r.source})
	}
}

// maxDeathPasses bounds the death loop (Ref §8.1 step 12).
const maxDeathPasses = 50

// deathLoop is Ref §8.1 step 12: after the whole action, every unit alive at
// the start whose health is now 0 or less dies, heroes then enemies in line
// order. Guilt kills the source once anything has died. It repeats until a
// pass adds nothing.
func (r *actionRun) deathLoop() {
	for range maxDeathPasses {
		added := false
		for _, u := range slices.Concat(r.work.PlayerUnits, r.work.EnemyUnits) {
			if _, ok := u.Attributes["health"]; ok && r.aliveAtStart[u.ID] && !r.died[u.ID] && !u.IsAlive() {
				r.emit(model.Event{Kind: model.EventDied, TargetUnitID: u.ID})
				added = true
			}
		}
		if r.source != "" && r.face.Has(entity.KeywordGuilt) && len(r.died) > 0 && !r.died[r.source] {
			r.emit(model.Event{Kind: model.EventDied, TargetUnitID: r.source})
			added = true
		}
		if !added {
			return
		}
	}
}

// ready emits one DieReadied for a living hero source whose rampage killed
// something, or whose rescue saved a hero (ruling: both give one). A
// monster's die never acts twice in a round, so a monster readies nothing:
// an un-fired monster die would make Project count its attack again.
func (r *actionRun) ready() {
	if r.source == "" || r.died[r.source] || !aliveIn(r.work, r.source) || !r.work.IsPlayerUnit(r.source) {
		return
	}
	rampage := r.face.Has(entity.KeywordRampage) && len(r.died) > 0
	if rampage || r.rescued() {
		r.emit(model.Event{Kind: model.EventDieReadied, TargetUnitID: r.source})
	}
}

// rescued reports whether a rescue side saved a hero: one projected dead
// before the action is alive and no longer projected dead after it (oracle
// item 9). Heroes only, and never inside a projection.
func (r *actionRun) rescued() bool {
	if !r.face.Has(entity.KeywordRescue) || r.depth > 0 || !r.start.IsPlayerUnit(r.source) {
		return false
	}
	before, after := Project(r.start), Project(r.work)
	for _, h := range r.start.PlayerUnits {
		if r.aliveAtStart[h.ID] && before.Doomed(h.ID) && aliveIn(r.work, h.ID) && !after.Doomed(h.ID) {
			return true
		}
	}
	return false
}

// shieldsOf is unit id's shields, 0 when it or the attribute is missing.
func shieldsOf(combat model.CombatModel, id string) int {
	u, ok := findUnit(combat, id)
	if !ok {
		return 0
	}
	return u.Attributes["shields"].Base
}

// findUnit returns the unit with id, searching players then enemies.
func findUnit(combat model.CombatModel, id string) (entity.Unit, bool) {
	for _, units := range [][]entity.Unit{combat.PlayerUnits, combat.EnemyUnits} {
		if i := slices.IndexFunc(units, func(u entity.Unit) bool { return u.ID == id }); i >= 0 {
			return units[i], true
		}
	}
	return entity.Unit{}, false
}

// Apply returns combat with events applied in order. It is the only code
// that changes a unit's health and shields, the party's mana, side layers,
// statuses (Q4: an emptied entry is deleted) and readied dice for an
// action, and it never writes into its input: it
// clones every slice and map it writes. An unknown target or an
// EventInvalid changes nothing.
func Apply(combat model.CombatModel, events []model.Event) model.CombatModel {
	if len(events) == 0 {
		return combat
	}
	combat.PlayerUnits = slices.Clone(combat.PlayerUnits)
	combat.EnemyUnits = slices.Clone(combat.EnemyUnits)
	ownLayers, ownDice, ownStatuses := false, false, false
	for _, ev := range events {
		switch ev.Kind {
		case model.EventStatusGained, model.EventCleansed, model.EventUpkeepTicked:
			if _, ok := findUnit(combat, ev.TargetUnitID); !ok {
				continue
			}
			if !ownStatuses {
				combat.Statuses = model.CopyStatuses(combat.Statuses)
				ownStatuses = true
			}
			if st := applyStatus(combat.Statuses[ev.TargetUnitID], ev); st.IsZero() {
				delete(combat.Statuses, ev.TargetUnitID)
			} else {
				combat.Statuses[ev.TargetUnitID] = st
			}
		case model.EventManaGained:
			combat.Mana += ev.Value
		case model.EventPipsChanged, model.EventSideBlanked:
			if !ownLayers {
				combat.SideLayers = cloneLayers(combat.SideLayers)
				ownLayers = true
			}
			l := model.SideLayer{Face: ev.Face, Delta: ev.Value}
			if ev.Kind == model.EventSideBlanked {
				l = model.SideLayer{Face: ev.Face, Blank: true}
			}
			combat.SideLayers[ev.TargetUnitID] = append(combat.SideLayers[ev.TargetUnitID], l)
		case model.EventDieReadied:
			if !ownDice {
				combat.RolledDice = maps.Clone(combat.RolledDice)
				combat.ActivatedDice = maps.Clone(combat.ActivatedDice)
				ownDice = true
			}
			if rd, ok := combat.RolledDice[ev.TargetUnitID]; ok {
				rd.Fired = false
				rd.Uses = 0 // a readied die gets its full uses again (oracle 10)
				combat.RolledDice[ev.TargetUnitID] = rd
			}
			if combat.ActivatedDice != nil {
				combat.ActivatedDice[ev.TargetUnitID] = false
			}
		case model.EventDamaged, model.EventShielded, model.EventHealed, model.EventDied, model.EventMaxHealthGained:
			for _, units := range [][]entity.Unit{combat.PlayerUnits, combat.EnemyUnits} {
				if i := slices.IndexFunc(units, func(u entity.Unit) bool { return u.ID == ev.TargetUnitID }); i >= 0 {
					units[i].Attributes = applyEvent(units[i].Attributes, ev)
					break
				}
			}
		case model.EventDieUsed:
			combat.History = append(slices.Clip(combat.History), model.DieUse{
				UnitID:       ev.TargetUnitID,
				Face:         ev.Face,
				Pips:         ev.Value,
				Keywords:     slices.Clone(ev.Keywords),
				TargetUnitID: ev.ChosenTargetID,
			})
		case model.EventFled:
			combat = flee(combat, ev.TargetUnitID)
		case model.EventInvalid:
		}
	}
	if ownStatuses && len(combat.Statuses) == 0 {
		combat.Statuses = nil // a fight with no status holds none
	}
	return combat
}

// flee takes unit id out of its line and records it in Fled. combat's unit
// slices are already Apply's own; Fled is cloned by the append. An unknown
// id is a no-op.
func flee(combat model.CombatModel, id string) model.CombatModel {
	match := func(u entity.Unit) bool { return u.ID == id }
	if i := slices.IndexFunc(combat.PlayerUnits, match); i >= 0 {
		combat.Fled = append(slices.Clip(combat.Fled), model.FledUnit{Unit: combat.PlayerUnits[i], Index: i, Hero: true})
		combat.PlayerUnits = slices.Delete(combat.PlayerUnits, i, i+1)
		return combat
	}
	if i := slices.IndexFunc(combat.EnemyUnits, match); i >= 0 {
		combat.Fled = append(slices.Clip(combat.Fled), model.FledUnit{Unit: combat.EnemyUnits[i], Index: i})
		combat.EnemyUnits = slices.Delete(combat.EnemyUnits, i, i+1)
	}
	return combat
}

// cloneLayers copies m and each unit's layer slice, so appends never reach
// the input. It returns a non-nil map.
func cloneLayers(m map[string][]model.SideLayer) map[string][]model.SideLayer {
	out := make(map[string][]model.SideLayer, len(m)+1)
	for k, v := range m {
		out[k] = slices.Clone(v)
	}
	return out
}

// applyEvent returns a copy of attrs with a unit event applied. Health has
// no floor: a unit goes below 0 mid-action and a dead unit keeps it (oracle
// 2026-12-13, item 1).
func applyEvent(attrs map[string]core.Attribute, ev model.Event) map[string]core.Attribute {
	switch ev.Kind {
	case model.EventDamaged:
		attrs = core.CopyAttributes(attrs)
		if h, ok := attrs["health"]; ok {
			h.Base -= ev.Value - ev.ShieldAbsorbed
			attrs["health"] = h
		}
		if s, ok := attrs["shields"]; ok {
			s.Base -= ev.ShieldAbsorbed
			attrs["shields"] = s
		}
	case model.EventShielded:
		attrs = core.CopyAttributes(attrs)
		if s, ok := attrs["shields"]; ok {
			s.Base += ev.Value
			attrs["shields"] = s
		} else if ev.Value > 0 {
			attrs["shields"] = core.Attribute{Name: "shields", Base: ev.Value, Min: 0}
		}
	case model.EventHealed:
		attrs = core.CopyAttributes(attrs)
		if h, ok := attrs["health"]; ok {
			top := h.Base
			if mh, ok := attrs["max_health"]; ok {
				top = mh.Base
			}
			h.Base = min(h.Base+ev.Value, top)
			attrs["health"] = h
		}
	case model.EventMaxHealthGained:
		attrs = core.CopyAttributes(attrs)
		if mh, ok := attrs["max_health"]; ok {
			mh.Base += ev.Value
			attrs["max_health"] = mh
		}
	case model.EventDied:
		attrs = core.CopyAttributes(attrs)
		if h, ok := attrs["health"]; ok {
			h.Base = min(h.Base, 0)
			attrs["health"] = h
		}
	case model.EventInvalid, model.EventManaGained, model.EventPipsChanged, model.EventSideBlanked, model.EventDieReadied,
		model.EventDieUsed, model.EventFled, model.EventStatusGained, model.EventCleansed, model.EventUpkeepTicked:
	}
	return attrs
}
