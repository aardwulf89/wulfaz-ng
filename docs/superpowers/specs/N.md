# N: Hub and zone expeditions

## Intent

A run is one linear route of 20 fights in 5 zones (spec H, modelled on
Slice & Dice Classic). The user wants a Darkest Dungeon shape instead:

- a **hub** between runs;
- each **zone** is a self-contained run, an **expedition**, picked from
  the hub;
- the **party carries over** from one expedition to the next;
- zones **unlock as a tree**: one is open at the start, and clearing it
  opens a few more.

The hub replaces the 20-fight run. Classic mode goes away.

The decisions below came out of a grilling session and were confirmed by
the user. Where this doc says "Decided", the user decided it. Where it
says "Proposed" or "builder's call", the author worked it out and the
builder may depart from it, logging the ruling.

## Goals

- A campaign is a series of expeditions from one hub, with one party.
- Zones unlock along a tree declared in the route data.
- Losing an expedition costs that expedition's gains, never the campaign.
- Clearing the last zone wins the campaign.
- The campaign survives quitting the game (a save file).
- The sim plays whole campaigns and reports per-zone clear rates, so
  zones in one tier can be tuned to match.

## Non-goals

- No way to lose a campaign. That is a separate design for later.
- No shop, recruiting, town buildings, currency, stress, or injuries.
- No new zones. The 5 existing zones are the tree.
- No map-style hub. The hub is a plain list of zone cards (the user
  dropped the layout phase).
- No save migration. An old or broken save is shown as unusable.
- No save slots. One campaign file.
- No unit reordering (spec E removed it; it stays removed).

## Anti-goals

- Farming a cleared zone must not out-level the tree: replays give no
  level-ups.
- One branch of a tier must not be the obviously right pick on
  difficulty: same-tier zones are tuned to match.
- Determinism must hold: one campaign seed replays the whole campaign.

## How it works today (facts)

- `tea.Model` holds the party in flat fields: `PlayerRoster`, `Bag`,
  `Equipped`, `DiedLastFight`. The party view, item drag, renderer and
  sim read them directly.
- `FightNumber` is the place in the whole route. `Route.FightAt`,
  `FightLabel`, `RewardIsLevelUp`, `Model.FightSeed` and `drawSeed` key
  off it.
- Encounters carry `Zone` and `Boss`; `encounterPool(c, zone, boss)`
  already draws per zone.
- `RunStarted` (from `PhaseMenu`) resets the model, sets seed, content
  and roster, and draws fight 1's card. `RunAbandoned` and
  `TitleReturned` reset to a fresh model via `fresh()`.
- `CombatEnded` on a player win resets HP (`rosterAfterWin`), then
  either ends the run (last route fight) or draws a reward
  (`drawReward`): level-up after odd fights, items after even ones.
- The title and end screens are a single card (SPACE/Enter/click).
- Phases: `PhaseMenu`, `PhaseCombat`, `PhaseInterCombat`,
  `PhaseRunEnded`.
- Nothing about a run is saved. The only file the game writes is
  `settings.kdl` in the working directory.
- The sim (`internal/sim`) drives the real runtime with a bot `Policy`
  choosing from `tea.Actions`, checks invariants, and ends a run at
  `PhaseRunEnded` or on `RunAbandoned`.
- Route data: `data/templates/routes/classic.kdl`, 5 zones of 4 fights:
  marches (Borderlands), barrows (Barrow Downs), mire (Sunken Mire),
  peaks (Frostpeaks), keep (Black Keep).
- Each role has levels 1–3; 5 starting units; 10 level-ups max the
  party.

## Approaches

**A. Flat party fields plus a `Campaign` group (picked).** The live party
stays in `PlayerRoster`, `Bag`, `Equipped`, so the party view, item drag
and renderer don't change. A new `Model.Campaign` holds progress (cleared
zones, expedition count) and the party snapshot taken when an expedition
starts. Defeat or abandon copies the snapshot back; a clear drops it. In
the hub there is no snapshot and the live fields are the campaign's
party.

**B. `Campaign` / `Expedition` split.** The campaign holds the committed
party; the expedition works on a copy and commits it on a clear. Cleaner
model, but every reader of the party fields (dozens of tests included)
changes, and equipping needs a hub path and an expedition path.

**C. Campaign outside the Model, in `app`.** Dropped: hub state would sit
outside the serializable Model, so it couldn't be saved, replayed or
simulated, against the project's TEA rules.

The user picked A: it gets B's behavior for a fraction of the churn.

## Design

### Decided (the user's)

Structure
- The hub replaces the 20-fight Classic run, which is removed.
- From the hub you pick a zone; an expedition is that zone's fights, the
  last one its boss. Zone length stays the route KDL's `fights=` (4 each
  today).
- The party carries over between expeditions: units, levels, bag,
  equipped items.

Unlocks
- Borderlands is open at the start. Clearing it opens Barrow Downs and
  Sunken Mire. Clearing **either** opens Frostpeaks. Clearing Frostpeaks
  opens Black Keep.
- A zone is cleared when its boss is beaten once. A cleared zone stays
  open for replays.
- Each zone declares its prerequisites in the route KDL, as any-of or
  all-of.
- Zones in one tier are tuned to about the same difficulty: Sunken Mire
  is retuned down to match Barrow Downs.
- The 5 existing zones only.

Within an expedition
- Rewards count from the expedition's start. First clear: level-up after
  fight 1, items after fight 2, level-up after fight 3, items after the
  boss.
- Replaying a cleared zone skips the level-up screens: items after
  fight 2 and after the boss only.
- Equipping and arranging items (bag order, item slots) stay available
  between fights.
- The expedition snapshots roster, bag and equipped items when it starts.
  Defeat, or abandoning (from the pause menu or a between-fight screen),
  restores the snapshot and returns to the hub. Item changes made
  mid-expedition are undone too.
- Each expedition's seed derives from the campaign seed and the count of
  expeditions taken; one seed replays the whole campaign.

Hub
- The hub is the zone list plus the existing party screen (equip from
  the bag, arrange items). No shop, recruiting, buildings or currency.
- No unit reordering: spec E's removal stands. "Arranging" means items
  only.
- Back in the hub the party is at full HP, with the died-last-fight flag
  cleared.
- Every expedition ends on a results screen before the hub: outcome,
  zones unlocked, levels gained, items found (or lost).
- The hub's look is a plain list of zone cards. No map.

Campaign
- Clearing Black Keep shows a victory screen, then the title. A new
  campaign starts from a fresh roster.
- A campaign cannot be lost (for now).
- Title screen: "Continue" when a save exists, "New Campaign" always.
  One save slot; starting a new campaign over a save asks to confirm.

Saving
- Autosave on every return to the hub. Quitting mid-expedition counts as
  abandoning it.
- The save is JSON at `os.UserConfigDir()/wulfaz/campaign.json`.
- A save that fails to load (corrupt, or an older version) hides
  Continue and shows a one-line notice; the file is not overwritten
  until a new campaign starts. No migration.

Sim
- `cmd/sim` plays whole campaigns with a fixed policy: pick the
  lowest-tier open zone not yet cleared; after a defeat retry the same
  zone; never replay a cleared zone; take the existing auto-picks for
  rewards.
- `-max-expeditions` (default 30) stops a campaign that never wins and
  reports it as "stalled".
- The report gives clear rates per zone and per attempt, the campaign
  win rate, expeditions to a win, and the stalled count.

### Consequences the user saw

- Going straight through (Borderlands, one tier-2 zone, Frostpeaks,
  Keep) yields 8 level-ups; clearing the optional second tier-2 zone
  yields all 10. That is the reason to go back for it.

### Proposed (the author's; the builder may depart with a logged ruling)

Route data
- Prerequisites as zone properties: `requires="marches"` (all-of, a
  space-separated list) and `requires-any="barrows mire"` (any-of). A
  zone with neither is open at the start. Validation: every named zone
  exists; no cycles; at least one start zone; a zone has at most one of
  the two properties.
- A zone's **tier** is its depth in the tree: start zones are 0; all-of
  takes 1 + the deepest prerequisite, any-of 1 + the shallowest. Used by
  the sim policy and (optionally) the hub's ordering.
- Rename the file to `routes/campaign.kdl`, route id `campaign`. Still
  exactly one route.

Model (approach A)
- `Model.Campaign` (a struct in `model`): `Cleared map[string]bool`,
  `Expeditions int` (count started), `HasSnapshot bool` and the snapshot
  (`Roster []entity.Unit`, `Bag []string`, `Equipped
  map[string][2]string`), plus the current expedition's `ZoneID` and
  whether it is a replay (zone already cleared at its start).
- Phases: add `PhaseHub` and `PhaseExpeditionEnded`. `PhaseRunEnded`
  becomes the campaign victory screen (rename to `PhaseCampaignWon` is
  the builder's call).
- `FightNumber` becomes the fight's place in the expedition (1-based),
  reset at each expedition start. `Route.FightAt` is replaced by a
  per-zone lookup (`zone`, `n` → boss when `n == zone.Fights`).
- `FightLabel` reads "Fight 2/4 — Borderlands".
- Seeds: an expedition seed `Seed + int64(Expeditions)*K` (K a large
  prime, distinct from the fight and draw multipliers). `FightSeed` and
  the draw seeds derive from the expedition seed instead of `Seed`.
- Reward rule generalised to any zone length: after a non-last fight,
  odd = level-up, even = items; after the boss, items. On a replay a due
  level-up screen is skipped (no screen; straight to the next fight's
  card). The existing fallback (due type yields nothing → the other
  type; neither → skip) stays.
- Black Keep is the last zone: its boss win goes straight to the
  campaign victory screen with no reward (a reward there is moot). The
  builder may instead give the reward first.
- The boss reward screen (post-clear) offers no abandon: the zone is
  already cleared, so abandoning there would be ambiguous.

Msgs (past tense, `model` package)
- `CampaignStarted{Seed, Content, Roster}` replaces `RunStarted`: from
  `PhaseMenu` to `PhaseHub`. Roster from `StartingRoster`.
- `ZoneSelected{ZoneID}` (input): in `PhaseHub`, for an open zone. Takes
  the snapshot, increments `Expeditions`, sets the zone and replay flag,
  `FightNumber = 0`, `DrawCounter = 0`, `PhaseInterCombat`, draws fight
  1's card.
- `ExpeditionAbandoned{}` replaces `RunAbandoned`: restores the
  snapshot, ends the expedition as a defeat (results screen).
- `ResultsClosed{}` (input): `PhaseExpeditionEnded` → `PhaseHub`;
  clears `DiedLastFight`.
- `TitleReturned{}` stays: campaign victory → title (fresh model).
- `CampaignLeft{}` (input, meta): hub → title. In N1 this drops the
  campaign; with N2 it is safe because the hub state is saved.
- Expedition end, in one place: on defeat, restore the snapshot; on a
  clear, mark the zone cleared, drop the snapshot. Either way record an
  `ExpeditionResult` on the Model (outcome, zone, newly unlocked zone
  IDs, level-ups gained as unit/from/to, items gained, items lost) for
  the results screen, computed by diffing the snapshot against the live
  party before restoring or dropping it.

Screens (N1, plain)
- Hub: one card per open zone, in tier then route order, each showing
  name, tier, cleared/new, and fight count; locked zones listed greyed
  with what unlocks them. A "Party" card opens the existing party view
  for equipping (`renderParty`), with a way back. Keys text and ESC
  follow the existing title/end conventions (ESC in the hub =
  `CampaignLeft`).
- Results screen: the single-card pattern of today's end screen, with
  the `ExpeditionResult` lines.
- Victory screen: today's end screen, worded for the campaign.

Saving (N2)
- The save is a `CampaignSave` struct, not the whole Model: format
  version, campaign seed, `Campaign` (cleared, expeditions), roster,
  bag, equipped. Content is not saved; it is re-snapshotted from the
  registry on load.
- Writing is a Cmd: `Update` returns `SaveCampaign(path, save)` when it
  enters `PhaseHub` and when it handles `ZoneSelected` (the second save
  stores the pre-expedition party with `Expeditions` already counted, so
  quitting mid-expedition can't replay the same seed). The Cmd writes to
  a temp file and renames it, then returns `CampaignSaved{Code,
  Message}`. The path is a Model field set by `CampaignStarted` /
  `CampaignResumed`; empty (the sim) means no save Cmd.
- A failed write shows a one-line notice in the hub; play continues.
- Loading: the app reads and validates the file at startup (JSON decode,
  format version, every item and template ID present in the content).
  A valid save shows Continue, which sends `CampaignResumed{Save,
  Content, Path}` → `PhaseHub`. An invalid one sets the title notice.
- New Campaign over a usable save asks to confirm (a second
  SPACE/click, or a confirm card). An unusable save has nothing to keep:
  New Campaign replaces it at once (partner ruling, 2026-12-13,
  replacing "an unusable save counts as a save").
- Format version (partner ruling, 2026-12-13, replacing P3a's Model-shape
  hash, which refused the save on every Model change during development):
  the file is `{"version": N, "model": ...}` with a hand-bumped
  `tea.SaveVersion`. Fields decode leniently (new fields start at zero,
  removed ones are dropped); a version mismatch reports both numbers.
- Winning the campaign deletes the save (a Cmd, then a `SaveDeleted`
  Msg), so the title after a win shows no Continue. The campaign is over
  (Decided: a new campaign starts from a fresh roster); a kept pre-Keep
  save would let the player replay the win.

Sim (N1 and N3)
- A campaign is one sim run. It ends at campaign victory or after
  `-max-expeditions` expeditions (stalled). The step cap scales with
  the expedition cap.
- Policy for the hub: lowest-tier open uncleared zone; ties within a
  tier broken by the seed (so each tier-2 zone is the first pick in
  about half the runs, which N3's matched-difficulty comparison needs);
  after a defeat the same zone.
- Fight records gain the expedition index and zone ID.
- N1 keeps the existing report honest rather than extending it: per-fight
  tables are keyed by zone and fight-in-expedition instead of the global
  fight number; "run won" becomes "campaign won"; a defeat no longer ends
  the run, so "died at" counts expedition defeats. Baselines saved before
  N1 are not comparable with ones after (accepted; re-save the baseline).
- `-fight N` (`Config.JumpTo`) becomes: cheat-win every fight of the
  first N expeditions under the policy, then play on. Its "cheated past
  the route" rule becomes "past campaign victory".
- Chaos mode's meta actions: `ExpeditionAbandoned` (now a revert, the
  run goes on); never `CampaignLeft`.
- `ScoreReads` / `ScoreIgnores` updated for the new fields (the bot's
  Score reads campaign progress where it read route progress).

Tuning (N3)
- "Matched" means: over `-runs 200`, the first-attempt clear rate of
  Sunken Mire is within 5 percentage points of Barrow Downs', each
  measured on the runs where it was the first tier-2 pick.

### Left to the builder

- Names of new types, fields and phases beyond those above.
- How the party view is entered and left from the hub.
- Exact wording on the hub, results and victory screens.
- Whether `Route` keeps a `Length()` (nothing should need it).

## Phases

The order below is the order of work. Each phase gets its own plan,
branch and session.

**Across phases:** the project's CLAUDE.md rules (TEA: Model is plain
data with no pointers, Msgs past-tense and serializable, Update pure,
sequential effects through intermediate Msgs, `json.Marshal(model)`
works; the layer rules; UI calls checked against the module cache
source). Templates stay KDL 1.0. Rejection tests are rows in
`internal/tea/guard_test.go`. Classic mode is removed, not kept beside
the campaign. A campaign cannot be lost.

### N1: Campaign flow

- **Purpose:** Turn the 20-fight run into a hub and zone expeditions,
  playable end to end: route prerequisites, the `Campaign` group,
  `PhaseHub` and `PhaseExpeditionEnded`, per-expedition fight numbering,
  seeds and rewards, the snapshot and its restore, healing on return,
  campaign victory, and plain hub, results and victory screens. The sim
  plays whole campaigns under the fixed policy and the expedition cap,
  so its invariant checks keep running.
- **Limits:** No save file or Continue (N2). No new report metrics or
  tuning (N3). The hub is a plain list of cards; no map.
- **Decided:** Every item under Structure, Unlocks (except the Mire
  retune), Within an expedition, Hub and Campaign above, except the
  title-screen Continue/confirm (N2). Sim: the fixed policy and
  `-max-expeditions` (default 30, stalled campaigns counted).
  End round (Record): the N1 screens never seen on a display (hub, results, victory) are the user's own manual check, done the next time they run the game, together with N2's; not tracked: `WULFAZ_SAVE=/tmp/x.json go run ./cmd/wulfaz`, title → New Campaign → hub → equip an item → Borderlands → abandon → results → hub → leave → Continue → New Campaign → confirm.
- **Proposed:** Route data, Model, Msgs, Screens and the N1 part of Sim
  under Proposed above.
- **Depends on:** none
- **Waits on:** none
- **Issues:** none

### N2: Saving

- **Purpose:** The campaign survives quitting: autosave on every return
  to the hub, Continue and New Campaign on the title, confirmation
  before replacing a save, a notice for a save that won't load.
- **Limits:** One slot, no migration, no saving mid-expedition beyond
  the expedition-start save. The sim never saves.
- **Decided:** Everything under Saving above; the title-screen items
  under Campaign. End round (Record): the N2 title and save screens never
  seen on a display are part of the same manual walkthrough recorded
  under N1; not tracked.
- **Proposed:** Saving (N2) under Proposed above.
- **Depends on:** N1
- **Waits on:** none
- **Issues:** none

### N3: Campaign report and tier tuning

- **Purpose:** The sim report shows clear rates per zone and per
  attempt, the campaign win rate, expeditions to a win and the stalled
  count, with baseline save/compare covering them. Then Sunken Mire is
  retuned down to match Barrow Downs, measured with the new report.
- **Limits:** Only Mire is retuned for tier matching; other zones'
  balance is out of scope unless the report shows a zone the policy
  cannot clear at all (then report it, don't fix it here).
- **Decided:** The report contents under Sim above; same-tier zones
  matched by retuning Mire down. End round (Record): no retune now; the
  user ruled balancing unsound during early, rapid development (mid-N3).
  The sim's tier lines (`-random 0.7`) stay for later; a later retune
  first decides what `TestRealContent_DifficultyCurve` checks for
  same-tier zones.
- **Proposed:** The tie-break and "matched" threshold under Sim and
  Tuning above.
- **Depends on:** N1
- **Waits on:** none
- **Issues:** none

**Carried:** none
