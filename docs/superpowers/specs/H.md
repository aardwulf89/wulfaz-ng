# H: Close the run loop

## Intent

A run currently has no end. Fights continue until the party loses, there's no
win condition, a loss (or quitting) closes the program, the title screen is
never shown, and enemies never get harder (the encounter pool is fixed and
`DrawFightOptions` ignores the fight number). You can't judge whether the game
is fun while that's true.

This spec closes the loop, the way Slice & Dice 3.3.14 Classic mode does
(facts from the snd-oracle; see "Reference" below):

- A run is a fixed, linear route of 20 fights in 5 zones of 4. The 4th fight
  of each zone is that zone's boss, and fight 20 is the final boss.
- After every win but the last comes one reward screen. Winning fight 20 ends
  the run in victory.
- Victory and defeat both lead to one plain end screen, then back to a working
  title screen, where a new run starts with a fresh seed.
- The zones get enough content to feel different, made from today's data
  format (faces, HP, width, commanders) by tweaking existing units and writing
  new ones.

## Goals

- A route data file defines the zones in order. Each encounter names its zone,
  and boss encounters say so.
- The easy/medium/hard fight choice, picks per tier, and the tiers themselves
  are removed.
- Rewards follow S&D: after winning fight N (N < 20), a level-up screen if N is
  odd, an item screen if N is even.
- Winning fight 20 ends the run in victory. Losing any fight ends it in defeat.
- A working title screen, and one end screen for both outcomes.
- Starting from the title screen gives a fresh run with a fresh seed, without
  restarting the program.
- Pause-menu Quit ends the run and goes to the title screen. ESC on the title
  screen exits the program.
- Five zones of content: tweaked existing enemies, about 6–8 new enemy unit
  types, 5 bosses, and 3–4 normal encounters per zone, getting harder from zone
  to zone.
- The game's theme changes from mechs to generic fantasy. All new content is
  fantasy, and the existing content (player roles, enemies, commanders,
  encounters, tags) is re-themed to match.

## Non-goals

- Records across runs (best fight, wins/losses, streaks), run history, a stats
  panel, and save/resume. Nothing new is written to disk (partner's decision A).
- Generating enemy groups by simulation, or scaling enemy stats by fight
  number. Difficulty comes only from the hand-written zone pools. Tuning by
  simulation is a later step.
- Difficulty settings, modes, blessings/curses, random events, party layout
  choice, and run rerolls.
- New face types, keywords, the trigger pipeline in data, new item effect
  kinds, and parts/mounts.
- Zone backgrounds or music, a minimap graphic, and new sound effects.
- Retrying the same seed from the end screen. The seed is only shown.

## Anti-goals

- No second way of choosing an encounter (no leftover tier code next to
  zones).
- Enemy stats are never multiplied by fight or zone number.
- No Slice & Dice proper names or distinctive coined names (bosses such as
  Magrat or Hexia, zone names Forest/Dungeon/Catacombs/Lair/Pit, item names
  such as Big Heart or Castor Root). Common fantasy nouns (goblin, wolf, archer,
  knight) are fine, even where S&D also uses them.
- No mech theming left in data or player-facing text (`mech` tags, mech part
  names, "lance"/"wing" encounter names).
- Nothing from one run carries into the next (roster, bag, slots, died flags,
  fight number, draw counter, combat state). Only Settings survive.

## Constraints

- The TEA rules in CLAUDE.md:
  - Msgs are past tense and live in `model`.
  - `Update` stays pure. Picking the new seed (randomness or the clock) happens
    in a Cmd or in the app, never in `Update`, and reaches `Update` inside a
    Msg.
  - A Msg that `Update` ignores in a given phase gets a row in
    `internal/tea/guard_test.go`, and `scripts/guard-mutants` must report 0
    survived.
- Layers: the route template type lives in `internal/template`. No new
  `internal/` package.
- Templates are KDL 1.0.
- Today's content rules still apply: one 6-face die per unit template; each
  encounter has exactly one command template carrying the command tag; an
  enemy column's widths add up to at most `template.ColumnHeight` (10).
  Commanders have no HP and don't decide a fight (`checkCombatEnd`).
- Ebitengine/Ebitenui calls are checked against the module cache source (see
  CLAUDE.md).
- Slice & Dice behavior comes only from the snd-oracle agent. Never read
  Slice & Dice code.

## Reference: what S&D does (oracle, 3.3.14 Classic)

- 20 fights, linear, 5 zones × 4. Bosses at fights 4, 8, 12, 16, 20. A boss
  fight is a named boss with escorts of a set kind. The final fight has no
  special run rules.
- After fight N: N odd → level-up choice (lowest-level heroes only, 2
  options). N even → item choice. Bosses give no special reward. After fight 20
  there are no rewards: victory.
- Losing a fight (all heroes dead) ends the run. A hero that died starts the
  next fight at half max HP (minimum 1). Wulfaz already does both.
- Victory and Defeat share one end panel: the outcome, "Fight N/20", and a
  previous best. From there it's Quit to the title screen (or Stats). There's
  no retry and no visible seed.
- Monster stats never scale. Strength comes from which monsters appear.

## Approaches

How the route is represented (partner picked A):

- **A. Route file, with each encounter naming its zone.**
  `data/templates/routes/classic.kdl` lists the zones in order. Encounters
  carry `zone="…"` instead of `tier="…"`, and bosses add `boss=true`. This
  mirrors how encounters describe themselves today, and run length and zone
  order can change without code. Cost: one new template kind. **Picked.**
- B. Encounters name their zone, and zone order is fixed in Go. Smallest
  change, but run shape becomes a code change.
- C. The route file lists encounter IDs per zone, and encounters don't know
  their zone. The whole run is visible in one place, but every encounter needs
  two edits.

Overall run shape (partner picked S&D's fixed route over keeping the fight
choice with a final boss, or a hybrid with forced bosses).

## Decided (partner)

- The run follows S&D's fixed linear route: 20 fights, 5 zones × 4, a boss as
  the last fight of each zone, the final fight a boss. The fight choice is
  removed.
- Route representation: approach A.
- Content: existing units are the starting point. Tweak them, and write and
  differentiate new enemies, bosses and encounters with the data format that
  exists today. This is in scope for this spec.
- End screen: plain, with nothing saved between sessions (option A).
- Theme: strip the mech theming and use generic fantasy, both for new content
  and for the current content.
- One spec, one plan (no phases).
- Balance checking doesn't matter at this stage: the builder's on-paper check
  is enough. No playtest gate, no automated balance test.

## Proposed (my calls; the builder may depart with a logged ruling)

### Route file

```kdl
// data/templates/routes/classic.kdl — KDL 1.0
route id="classic" {
    zone id="marches"  name="Borderlands"     fights=4
    zone id="barrows"  name="Barrow Downs"    fights=4
    zone id="mire"     name="Sunken Mire"     fights=4
    zone id="peaks"    name="Frostpeaks"      fights=4
    zone id="keep"     name="Black Keep"      fights=4
}
```

- Exactly one route is loaded, and the run uses it. The run length is the sum
  of `fights` (20). In each zone, the last fight is the boss fight and the
  others are normal fights.
- The zone names are placeholders. They mustn't be S&D's (Forest, Dungeon,
  Catacombs, Lair, Pit).
- Encounter syntax: `encounter id="…" name="…" zone="barrows" boss=true { … }`.
  `boss` defaults to false. `tier` is removed (an encounter that still has it
  is an error).
- `ValidateContent` also checks that:
  - there is exactly one route
  - every zone id is unique and `fights >= 1`
  - every encounter's zone exists in the route
  - every zone has at least one normal encounter (if `fights >= 2`) and at
    least one boss encounter.

### Run flow

- Fight 1 is a normal encounter of zone 1. In general, fight N belongs to the
  zone whose fight range contains N, and it's the boss fight if it's the last
  in that zone.
- The encounter is drawn at random from that zone's normal or boss pool, with
  the existing seeded draw (`drawSeed`). If the pool has more than one entry,
  it avoids the encounter of the previous fight (a light version of S&D
  preferring variety).
- After a win at fight N < 20 comes one reward screen: level-up if N is odd,
  item if N is even.
  - Replaces `RewardScreens%2` alternation and `PicksForTier`.
  - The existing fallback stays: if the due type yields no option, offer the
    other type, and if neither does, skip the screen.
  - With 5 roles × 2 level-ups = 10 level-ups and 10 odd fights before 20, the
    party reaches max level just before the final boss.
- **The "next fight" card.** After the reward pick, the party view shows one
  card for the next fight, similar to today's fight cards: "Fight N/20 — Zone —
  Encounter name", with the enemy units, marked as a boss when it is one.
  - Clicking it, or key 1, starts the fight.
  - This keeps the moment to move items before a fight, which the fight choice
    used to provide.
  - The next encounter is drawn when this card appears, so the card shows what
    will actually be fought.
- Winning fight 20 → the end screen (victory), with no reward screen. Losing →
  the end screen (defeat).
- The sidebar round text shows "Fight N/20 — Zone name" between fights, and
  the combat sidebar shows the same alongside the round.

### Title screen, end screen, starting again

- The app opens on the title screen. `App.New` no longer starts the run.
  - Start (SPACE, Enter, or a click on a "Start" card) begins a run.
  - ESC exits the program.
- A fresh seed for each run. The title screen's Start leads to a Msg carrying
  the new seed, the content snapshot and the starting roster (e.g. an extended
  `RunStarted{Seed, Content, Roster}`).
  - The seed comes from outside `Update` (the app's clock or a Cmd).
  - `Update` resets every run field to its zero or initial value, keeping only
    Settings and Version.
  - A `WULFAZ_SEED` env var to force a seed for debugging is my proposal. It's
    cheap and helps balancing later.
- The end screen (one screen; the outcome decides the title and color):
  ```
  ===== VICTORY =====          ===== DEFEAT =====
  Fight 20/20 — Black Keep      Fight 13/20 — Frostpeaks
                                Lost to: Ogre Warband
  Final party:
    Warrior L3  Knight L3  Cleric L3  Rogue L3  Archer L3
  Seed: 1733750400123
  SPACE / click: back to title      ESC: quit
  ```
  - The final party is the roster with each unit's template name and level.
    Equipped items are optional (the builder's call).
- Pause-menu Quit ends the run and goes to the title screen (it no longer
  closes the program). Between fights (reward screen or next-fight card), ESC
  with no drag in progress does the same: it abandons the run and goes to the
  title screen, with no confirmation, just like pause-menu Quit. (My call: it
  keeps today's single ESC exit path, and nothing is recorded, so abandoning
  costs nothing.)
- Fight 1 also starts from the next-fight card, so there's one path for
  drawing a fight. After Start, the party view shows the starting party and
  the fight 1 card. (My call: it removes the separate `DrawFirstFight` path and
  lets the player see the first enemies.) On the end screen, ESC exits, and SPACE or a click
  returns to the title screen.
- `PhaseGameOver` is replaced by, or renamed to, an end phase that records the
  outcome (victory/defeat), the fight and zone reached, and the encounter that
  won (for defeat). The app returns `ebiten.Termination` only on an explicit
  exit from the title or end screen.

### Re-theme (existing content)

Theming lives only in the data files and in tests that load the real data. Go
identifiers and UI text have no mech terms. What changes:

- **Player roles** (IDs, file names, and the `role=` lines, with `_2`/`_3`
  levels):
  - brawler → warrior
  - guardian → knight
  - medic → cleric
  - vanguard → rogue
  - gunner → archer
  - The dice stay as they are: this is a rename, not a rebalance.
- **Commanders:** `player_command` → a fantasy commander, e.g. `warlord`.
  `enemy_command` → e.g. `warchief`. The `command` tag stays, because code
  depends on it.
- **Enemies:** `small_mech`, `medium_mech` and `large_mech` become fantasy
  creatures (e.g. goblin, orc, ogre) as part of the content tweak below.
- **Tags:** drop `mech`, `light` and `heavy`. Keep `small`/`medium`/`large` and
  `command`.
- **Parts and mounts:** remove the inert `parts` blocks (arms, torsos) from the
  enemy templates. The parts code itself is untouched (it's a non-goal).
- **Encounters:** renamed as they're reworked into zones ("Heavy Lance",
  "Assault Wing" and the rest go away).
- **Starter items:** keep their effects, and give the six S&D-named items
  (Leather Vest, Big Shield, Big Heart, Castor Root, Citrine Ring, Wooden
  Armour) original fantasy names, per the anti-goal.
- **Tests:** tests that load `data/templates` follow the new IDs. Tests with
  their own fixtures that happen to say "mech" can stay as they are.
- **Player-facing text:** keep "WULFAZ" as the title.
- The final names above are suggestions. The builder may choose others within
  the anti-goals.

### Content

- Target: each zone feels different, and difficulty rises from zone to zone.
  Content uses only what the format can say: die faces (damage/shield/heal/
  blank and their values), HP, combat_width 1–3, tags, and the encounter's
  commander.
- **Tweak** the three re-themed generic enemies (from `small_mech`,
  `medium_mech` and `large_mech`) so that each plays differently (not just
  bigger), e.g. a goblin swarm unit with low damage, an ogre with shield faces.
- **About 6–8 new regular fantasy enemies** with clear roles, e.g. a shield
  bearer that shields allies, a shaman that heals, a glass-cannon archer (high
  damage, low HP), a blank-heavy troll, a cheap filler such as rats or
  skeletons.
- **5 bosses**, one per zone, each its own unit template, plus escorts of a set
  kind, in the S&D style. Each zone's boss is stronger than the previous
  zone's.
  - A boss encounter may name a stronger commander template (for example one
    with better faces).
  - The final boss is the hardest fight in the run.
- **3–4 normal encounters per zone.** Zone 1 introduces light units. Later
  zones add heavier units and mixed support. The existing 6 encounters are
  reassigned or reworked into these.
- The column height budget (10) limits the size of each group.
- Optional: a few new items using existing effect kinds (`max_hp`, `set_side`,
  `add_pips`), so the 9 item screens aren't all drawn from 6 items. This is the
  builder's call.
- Balance: set by an on-paper check. For each zone, compare the party's
  expected damage and HP at the level it will have there against the zone's
  enemy HP and damage. The target: a full run is winnable with sensible play,
  and zone 1 is not a guaranteed loss. No playtest gate and no simulator in
  this spec (see Decided).

## Left to the builder

- Names of new units, bosses, encounters and zones (not from S&D).
- The exact Msg names and phase layout for title/end screens, within the TEA
  rules.
- Whether the title and end screens use cards (like the party view) or plain
  text with key hints.
- The layout of the "next fight" card, and whether the combat sidebar shows the
  zone.
- How to remove the tier and fight-choice code: delete it, or turn it into the
  zone and next-fight code.
- How the content's exact numbers are set.
- Reworking the dev screenshot harness (`internal/app/shot.go`, `WULFAZ_SHOT`).
  It assumes the run starts in `App.New` and picks a "hard" tier option, so it
  has to drive Start and the next-fight card instead.

## Docs

None. Every project doc except the specs and plans has been removed.
