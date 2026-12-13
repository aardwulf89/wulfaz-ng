package tea

import (
	"maps"
	"slices"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/template"
)

// Campaign flow (spec N): the hub picks a zone; an expedition plays the
// zone's fights from a snapshot of the party; it ends cleared, defeated or
// abandoned on the results screen, then back to the hub. Beating the final
// zone's boss wins the campaign.

// expeditionSeedStep spaces the expeditions' seeds apart.
const expeditionSeedStep = 15_485_863

// ExpeditionSeed is the base seed of the current expedition's draws, so each
// expedition rolls differently while one campaign seed replays them all.
func (m Model) ExpeditionSeed() int64 {
	return m.Seed + int64(m.Campaign.Expeditions)*expeditionSeedStep
}

// zone is the current expedition's zone.
func (m Model) zone() template.Zone {
	z, _ := m.Content.Route.Zone(m.Campaign.ZoneID)
	return z
}

// startExpedition handles ZoneSelected: in the hub, with no drag, into a
// known open zone. It snapshots the party and draws the first fight's card.
func (m Model) startExpedition(zoneID string) (Model, model.Cmd) {
	if m.Phase != model.PhaseHub || m.ItemDrag.Active || !m.Content.Route.Unlocked(zoneID, m.Campaign.Cleared) {
		return m, nil
	}
	c := m.Campaign
	c.Snapshot = model.PartySnapshot{
		Roster:   DeepCopyUnits(m.PlayerRoster),
		Bag:      slices.Clone(m.Bag),
		Equipped: maps.Clone(m.Equipped),
	}
	c.HasSnapshot = true
	c.Expeditions++
	c.ZoneID = zoneID
	c.Replay = c.Cleared[zoneID]
	m.Campaign = c
	save := m.autosave() // the party as it sets out, the expedition counted
	m.FightNumber, m.DrawCounter, m.CurrentEncounterID = 0, 0, ""
	m.DiedLastFight = nil
	m.Phase = model.PhaseInterCombat
	m, draw := m.drawNextFight()
	return m, withSave(save, draw)
}

// canAbandon reports whether ExpeditionAbandoned is accepted: an expedition
// is under way, in a fight or between fights, and not on the boss's reward
// screen (the zone is already won there).
func (m Model) canAbandon() bool {
	if m.Phase != model.PhaseCombat && m.Phase != model.PhaseInterCombat || !m.Campaign.HasSnapshot {
		return false
	}
	bossReward := m.Phase == model.PhaseInterCombat && m.ChoiceType == model.ChoiceReward && m.FightNumber >= m.zone().Fights
	return !bossReward
}

// afterReward follows a reward screen (picked, empty or skipped): the boss's
// reward ends the expedition cleared; any other draws the next fight.
func (m Model) afterReward() (Model, model.Cmd) {
	if m.FightNumber >= m.zone().Fights {
		return m.endExpedition(model.OutcomeCleared, "")
	}
	return m.drawNextFight()
}

// endExpedition is the one place an expedition ends. A clear marks the zone;
// a defeat or an abandon restores the snapshot. Either way the party is
// healed, the results screen shows what changed, and the campaign is saved
// as the hub will hold it (so quitting on the results screen keeps it).
func (m Model) endExpedition(outcome model.ExpeditionOutcome, lostTo string) (Model, model.Cmd) {
	c := m.Campaign
	levelUps, items := partyDiff(c.Snapshot, model.PartySnapshot{Roster: m.PlayerRoster, Bag: m.Bag, Equipped: m.Equipped})
	res := model.ExpeditionResult{
		Outcome:  outcome,
		ZoneID:   c.ZoneID,
		Fight:    m.FightNumber,
		LostTo:   lostTo,
		LevelUps: levelUps,
		Items:    items,
	}
	if outcome == model.OutcomeCleared {
		before := c.Cleared
		c.Cleared = clearedWith(before, c.ZoneID)
		r := m.Content.Route
		for _, z := range r.HubOrder() {
			if !r.Unlocked(z.ID, before) && r.Unlocked(z.ID, c.Cleared) {
				res.Unlocked = append(res.Unlocked, z.ID)
			}
		}
	} else {
		m.PlayerRoster = DeepCopyUnits(c.Snapshot.Roster)
		m.Bag = slices.Clone(c.Snapshot.Bag)
		m.Equipped = maps.Clone(c.Snapshot.Equipped)
	}
	roster := make([]entity.Unit, len(m.PlayerRoster))
	for i, u := range m.PlayerRoster {
		roster[i] = nextFightVitals(u, false)
	}
	m.PlayerRoster = roster
	m.DiedLastFight = nil
	m.ChoiceType, m.RewardOptions = model.ChoiceReward, nil
	m.NextFight, m.HasNextFight = model.FightOption{}, false
	m.ItemDrag = model.ItemDragState{}
	m.Combat = model.CombatModel{}
	m = m.clearUndo()
	c.HasSnapshot, c.Snapshot = false, model.PartySnapshot{}
	m.Campaign = c
	m.Expedition = res
	m.Phase = model.PhaseExpeditionEnded
	return m, m.autosave()
}

// winCampaign ends the campaign after the final zone's boss: the zone is
// cleared and the snapshot dropped. There is no reward. The save is deleted:
// the campaign is over, and a kept save would let it be won again.
func (m Model) winCampaign() (Model, model.Cmd) {
	c := m.Campaign
	c.Cleared = clearedWith(c.Cleared, c.ZoneID)
	c.HasSnapshot, c.Snapshot = false, model.PartySnapshot{}
	m.Campaign = c
	m.Phase = model.PhaseCampaignWon
	if m.SavePath == "" {
		return m, nil
	}
	return m, DeleteSave(m.SavePath)
}

// clearedWith returns a copy of cleared with zoneID added.
func clearedWith(cleared map[string]bool, zoneID string) map[string]bool {
	out := maps.Clone(cleared)
	if out == nil {
		out = map[string]bool{}
	}
	out[zoneID] = true
	return out
}

// partyDiff lists what changed from before to after: the units whose
// template changed (after's roster order), and the items after holds beyond
// before's, counting bag and slots (sorted).
func partyDiff(before, after model.PartySnapshot) ([]model.LevelUpChange, []string) {
	var levelUps []model.LevelUpChange
	for _, u := range after.Roster {
		i := slices.IndexFunc(before.Roster, func(b entity.Unit) bool { return b.ID == u.ID })
		if i >= 0 && before.Roster[i].TemplateID != u.TemplateID {
			levelUps = append(levelUps, model.LevelUpChange{UnitID: u.ID, From: before.Roster[i].TemplateID, To: u.TemplateID})
		}
	}
	counts := itemCounts(after)
	for id, n := range itemCounts(before) {
		counts[id] -= n
	}
	var items []string
	for _, id := range slices.Sorted(maps.Keys(counts)) {
		for range counts[id] {
			items = append(items, id)
		}
	}
	return levelUps, items
}

// itemCounts counts a party's items, in the bag and in slots.
func itemCounts(p model.PartySnapshot) map[string]int {
	counts := map[string]int{}
	for _, id := range p.Bag {
		counts[id]++
	}
	for _, slots := range p.Equipped {
		for _, id := range slots {
			if id != "" {
				counts[id]++
			}
		}
	}
	return counts
}
