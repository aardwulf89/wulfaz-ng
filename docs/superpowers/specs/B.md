# B: Player Dice Lock Tween

## Intent

Make a player die's lock state readable at a glance. Today the only signal is an
orange outline. From now on a die's **position** carries the lock state: an
unlocked die sits half out of its unit's card, and a locked die sits inside it.
Short tweens move dice between the two positions.

## Goals

- When dice are rolled at the start of a round, they tween out of their card quickly.
- When the player locks a unit by clicking it, its dice tween into the card very quickly.
  When the player unlocks it, the dice tween back out.
- Every path that changes lock state animates the same way: click, ENTER
  (`AllDiceLocked`), the auto-lock when R spends the last reroll, Undo/Unlock-all,
  and round start.

## Non-goals

- No reroll animation on R. A real roll animation is planned separately (Q4).
- Enemy dice don't change: centered in their cards, never animated (Q6).
- No overshoot or bounce (Q8).

## Constraints

- No Model or Msg changes, so TEA purity and replay are untouched (Q2).
- Ebitengine calls are checked against `docs/ref/`.

## Decisions

| # | Decision | Rejected | Why |
|---|---|---|---|
| Q1 | "The box" is each player unit's own card. The "out" position is at its top edge, toward the enemy. | The board frame | Dice would lose their link to their unit. |
| Q2 | View-side diffing drives the tween. App/renderer keeps the last-seen lock state and a tween start per unit. | Model timestamps (`FloatingText.StartedAt` style) | They spread presentation timing through Msgs, Update handlers, and tests. Diffing covers every lock path for free. |
| Q3 | An unlocked die straddles the card's top edge: die center on the edge, 12px overhang. This applies to every player unit, including the command unit. | Fully clear of the card | There's no room above or below the command unit (20px to the board frame, about 26px to the screen bottom at 720px). |
| Q4 | R gets no reroll animation. | Dip-and-pop | The future roll animation covers it. |
| Q5 | Locked dice lose the orange outline (`colorOrangeLock`). Green (selected), red (fired), and the blank styling stay. | Keeping orange | Position already says it, and every die turns orange in the activation phase. |
| Q6 | Enemy dice don't change. | Mirroring toward the player | Enemies have no lock behavior yet. |
| Q7 | The unit ID stays where it is. A straddling die draws over it on narrow cards. | Moving the ID down | The user's call. |
| Q8 | Roll-out 150ms; lock-in and unlock-out 80ms; ease-out cubic; all named constants. | Overshoot or bounce | It's a feel question, tuned by playing. |

## Designer's calls (made during brainstorming, user didn't object)

- A unit the tracker hasn't seen before starts **inside** the card, so round 1's roll
  tweens out. The tracker resets when a new fight starts.
- The 150ms "roll-out" duration applies to a locked→unlocked change caused by
  a new round's roll. Every other change uses 80ms.
- If lock state flips mid-tween, the die reverses from where it currently is; it doesn't snap.
- Click hit regions follow the drawn (animated) position.

## Open

None. The timing constants are settled by playing.

## Left to the builder

- Where exactly the tracker lives (`internal/app` vs `ui/renderer`) and how it
  reaches `drawUnitDice`, for example as a per-unit offset map passed into rendering.
- How to detect "new round roll" vs "manual unlock" for the duration choice (for
  example a change in `combat.Round`, or a transition into `DicePhasePreview`).
- Tests for the tween math (offset at t=0, mid, end; reversal mid-tween).
