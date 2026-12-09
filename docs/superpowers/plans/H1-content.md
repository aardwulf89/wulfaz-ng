# H1 content: on-paper balance

Generated with the H1.6 content. Numbers are expectations per round, one roll per die, no rerolls, no items.

- **eD**: expected damage per round, the sum of damage faces / 6 over every die (commander included).
- **mit**: expected shield + heal per round (what blunts the other side's damage).
- **Party level** before fight N: floor(N/2) level-ups taken, lowest level first (spec H reward parity).
- **R-kill**: rounds for the party to deal the encounter's HP, HP / (party eD).
- **R-lose**: rounds for the encounter to deal the party's HP through its mitigation, party HP / max(0.5, enemy eD − party mit).
- A fight is comfortable when R-kill is well under R-lose. Rerolls and target choice add margin the table leaves out.

## Units

| Unit | Width | HP | Die | eD | mit | Role |
|---|---|---|---|---|---|---|
| goblin | 1 | 4 | D1 D1 D2 D2 B B | 1.00 | 0.00 | cheap filler: weak hits, a third blank |
| orc | 2 | 8 | D2 D2 D3 S2 B B | 1.17 | 0.33 | brute with a shield face |
| ogre | 3 | 14 | D4 D5 D6 B B B | 2.50 | 0.00 | heavy hitter, half blank |
| warg | 1 | 3 | D1 D2 D2 D3 D3 B | 1.83 | 0.00 | pack biter: frequent small hits, fragile |
| skeleton | 2 | 6 | S2 S3 D2 D3 D3 B | 1.33 | 0.83 | shield bearer |
| wight | 2 | 8 | D2 D3 D3 H2 H2 B | 1.33 | 0.67 | drainer: hits and mends its own |
| bog_shaman | 1 | 5 | H2 H3 H3 D1 D2 B | 0.50 | 1.33 | healer |
| bog_hulk | 3 | 18 | D4 D5 D6 B B B | 2.50 | 0.00 | blank-heavy brute, huge HP |
| ice_slinger | 1 | 4 | D3 D4 D5 B B B | 2.00 | 0.00 | glass-cannon archer |
| dark_knight | 2 | 12 | D4 D4 D5 S3 S3 B | 2.17 | 1.00 | elite: damage and shields |
| goblin_king | 2 | 12 | D2 D2 D3 D3 S2 B | 1.67 | 0.33 | zone 1 boss |
| barrow_king | 3 | 18 | D3 D3 D4 H3 H3 B | 1.67 | 1.00 | zone 2 boss |
| hag | 2 | 22 | D3 D4 D4 H3 H4 B | 1.83 | 1.17 | zone 3 boss |
| frost_giant | 3 | 28 | D4 D5 D6 D6 B B | 3.50 | 0.00 | zone 4 boss |
| dread_lord | 3 | 40 | D4 D5 D6 D6 S4 B | 3.50 | 0.67 | zone 5 boss |
| warchief (commander) | 3 | – | D2 D3 S2 H2 B B | 0.83 | 0.67 | zones 1-3 |
| dark_priest (commander) | 3 | – | D3 D4 S3 H3 B B | 1.17 | 1.00 | zones 4-5 |

## Bosses

Strength = HP + eD. It rises strictly by zone.

| Zone | Boss | HP | eD | Strength |
|---|---|---|---|---|
| Borderlands | goblin_king | 12 | 1.67 | 13.67 |
| Barrow Downs | barrow_king | 18 | 1.67 | 19.67 |
| Sunken Mire | hag | 22 | 1.83 | 23.83 |
| Frostpeaks | frost_giant | 28 | 3.50 | 31.50 |
| Black Keep | dread_lord | 40 | 3.50 | 43.50 |

## Zones

### Borderlands (fights 1–4, commander warchief)

- Party at fight 1: levels 1/1/1/1/1 (warrior, archer, knight, cleric, rogue), HP 40, eD 6.17, mit 3.67
- Party at fight 4 (boss): levels 2/2/1/1/1, HP 44, eD 7.67, mit 3.67

| Encounter | Units | Width | HP | eD | mit | R-kill | R-lose |
|---|---|---|---|---|---|---|---|
| Goblin Pack | goblin, goblin, goblin | 3 | 12 | 3.83 | 0.67 | 1.9 | 80.0 |
| Warg Pack | warg, warg, warg | 3 | 9 | 6.33 | 0.67 | 1.5 | 15.0 |
| Orc Scouts | orc, goblin, goblin | 4 | 16 | 4.00 | 1.00 | 2.6 | 80.0 |
| Goblin Riders | warg, goblin, warg | 3 | 10 | 5.50 | 0.67 | 1.6 | 21.8 |
| Goblin King (boss) | goblin, goblin_king, goblin | 4 | 20 | 4.50 | 1.00 | 2.6 | 52.8 |

### Barrow Downs (fights 5–8, commander warchief)

- Party at fight 5: levels 2/2/1/1/1 (warrior, archer, knight, cleric, rogue), HP 44, eD 7.67, mit 3.67
- Party at fight 8 (boss): levels 2/2/2/2/1, HP 48, eD 8.33, mit 5.00

| Encounter | Units | Width | HP | eD | mit | R-kill | R-lose |
|---|---|---|---|---|---|---|---|
| Skeleton Guard | skeleton, skeleton, skeleton | 6 | 18 | 4.83 | 3.17 | 2.3 | 37.7 |
| Wight Pair | wight, wight | 4 | 16 | 3.50 | 2.00 | 2.1 | 88.0 |
| Grave Robbers | orc, skeleton, goblin, goblin | 6 | 22 | 5.33 | 1.83 | 2.9 | 26.4 |
| Restless Dead | skeleton, wight, warg, warg | 6 | 20 | 7.17 | 2.17 | 2.6 | 12.6 |
| Barrow King (boss) | skeleton, barrow_king, skeleton | 7 | 30 | 5.17 | 3.33 | 3.6 | 96.0 |

### Sunken Mire (fights 9–12, commander warchief)

- Party at fight 9: levels 2/2/2/2/1 (warrior, archer, knight, cleric, rogue), HP 48, eD 8.33, mit 5.00
- Party at fight 12 (boss): levels 3/2/2/2/2, HP 52, eD 9.83, mit 5.33

| Encounter | Units | Width | HP | eD | mit | R-kill | R-lose |
|---|---|---|---|---|---|---|---|
| Hulk Bridge | goblin, bog_hulk, goblin | 5 | 26 | 5.33 | 0.67 | 3.1 | 96.0 |
| Bog Rites | orc, bog_shaman, orc, bog_shaman | 6 | 26 | 4.17 | 4.00 | 3.1 | 96.0 |
| Bog Hulks | bog_hulk, bog_hulk | 6 | 36 | 5.83 | 0.67 | 4.3 | 57.6 |
| Drowned Band | wight, bog_shaman, wight, ogre | 8 | 35 | 6.50 | 3.33 | 4.2 | 32.0 |
| Mire Hag (boss) | bog_shaman, hag, bog_shaman | 4 | 32 | 3.67 | 4.50 | 3.3 | 104.0 |

### Frostpeaks (fights 13–16, commander dark_priest)

- Party at fight 13: levels 3/2/2/2/2 (warrior, archer, knight, cleric, rogue), HP 52, eD 9.83, mit 5.33
- Party at fight 16 (boss): levels 3/3/3/2/2, HP 56, eD 10.83, mit 6.00

| Encounter | Units | Width | HP | eD | mit | R-kill | R-lose |
|---|---|---|---|---|---|---|---|
| Ice Slingers | ogre, ice_slinger, ice_slinger, ice_slinger | 6 | 26 | 9.67 | 1.00 | 2.6 | 12.0 |
| Ogre Band | ogre, warg, ogre, warg | 8 | 34 | 9.83 | 1.00 | 3.5 | 11.6 |
| Frost Wargs | warg, ogre, warg, ice_slinger | 6 | 24 | 9.33 | 1.00 | 2.4 | 13.0 |
| Stone Hulks | bog_hulk, ice_slinger, bog_hulk | 7 | 40 | 8.17 | 1.00 | 4.1 | 18.4 |
| Frost Giant (boss) | ice_slinger, frost_giant, ice_slinger | 5 | 36 | 8.67 | 1.00 | 3.3 | 21.0 |

### Black Keep (fights 17–20, commander dark_priest)

- Party at fight 17: levels 3/3/3/2/2 (warrior, archer, knight, cleric, rogue), HP 56, eD 10.83, mit 6.00
- Party at fight 20 (boss): levels 3/3/3/3/3, HP 60, eD 11.83, mit 7.00

| Encounter | Units | Width | HP | eD | mit | R-kill | R-lose |
|---|---|---|---|---|---|---|---|
| Dark Knights | dark_knight, dark_knight, ice_slinger, dark_knight | 7 | 40 | 9.67 | 4.00 | 3.7 | 15.3 |
| Keep Garrison | dark_knight, ogre, dark_knight, ice_slinger | 8 | 42 | 10.00 | 3.00 | 3.9 | 14.0 |
| Keep Cult | wight, bog_shaman, ogre, wight, ice_slinger | 9 | 39 | 8.83 | 3.67 | 3.6 | 19.8 |
| Dread Lord (boss) | dark_knight, dread_lord, dark_knight | 7 | 64 | 9.00 | 3.67 | 5.4 | 30.0 |

## Reading

Zone means over normal encounters (board HP, eD with commander). Both rise strictly by zone; `TestRealContent_DifficultyCurve` pins this.

| Zone | Mean HP | Mean eD |
|---|---|---|
| Borderlands | 11.8 | 4.92 |
| Barrow Downs | 19.0 | 5.21 |
| Sunken Mire | 30.8 | 5.46 |
| Frostpeaks | 31.0 | 9.25 |
| Black Keep | 40.3 | 9.50 |

- Hardest fight by HP × eD: **Dread Lord** (576), the final boss.
- Borderlands at level 1: every normal fight dies in under 3 rounds, far inside R-lose. Winnable at level 1.
- The Dread Lord at all level 3 takes the most rounds of the run to kill and stays inside R-lose; with rerolls and focus fire on the escorts, winnable with sensible play.
- R-lose is the loosest number here: it subtracts party mitigation wholesale. The tightest fights are the glass-cannon packs (Warg Pack, Frost Wargs, Restless Dead), not the bosses.
