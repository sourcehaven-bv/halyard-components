# Faces, days, rhythms and motion

Status: proposed on 2026-12-24

[Keel](keel.md) needs parts that Halyard components lack. Each part below is
generic: it must also serve an app that has nothing to do with people at work.
There is no wish to stay compatible with older clients or fixtures.

## 1. What is missing

| Need | Today | Proposal |
|---|---|---|
| A page that reads as a day, in order | `dashboard@1`: equal cards in a grid | Lens `agenda@1` |
| A face beside a name, everywhere | Only inside `contact@1` and `message@1` | Decoration `face@1` |
| When did this last happen, and when is it next? | A text field | Block `rhythm@1` |
| Changes that keep the eye on the item | Almost none in our lenses | Client rules, section 5 |

## 2. Lens `agenda@1`

One flowing column without card borders. The page's lead (vocabulary section
1) is its opening sentence, in larger type. Root groups follow in page order.
Blocks are `record@1`, `text@1`, `rhythm@1` and `entry@1`. An `aside@1`
(vocabulary 11.9) stands beside the column in a wide window and follows it on
a phone. An `entry@1` at the root stands under the lead.

A record with a `span` shows the start time at the leading edge; one with a
check (vocabulary 5.6) shows the box there. The label comes next, then at most
one line of fields that wraps and never scrolls. The lens has no props. Other
uses: a rota, a trip, a day at a clinic.

Fallback: a client without the lens draws the page as core defines.

## 3. Decoration `face@1`

On `record@1` and `contact@1`: a round picture before the label.

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `name` | string | empty | Whose face it is. Empty: the block's label. |
| `path` | string | empty | A server path to a picture, under the rules of `thumb@1`. Empty: initials. |

The colour comes from the hash of the name that `message@1` already uses. This
is an exception to vocabulary 2.1: the colour carries no meaning, so the
server does not send it. The face is hidden from screen readers.

## 4. Block `rhythm@1`

A line of time with the moments something happened and the next one.

| Prop | Type | Role | Meaning |
|---|---|---|---|
| `summary` | string | core | The same in words. It is the accessible text and the fallback. |
| `from`, `to` | string | core | The days the line covers. |
| `moments` | list of `moment` | | Past moments, at most 60. |
| `next` | string | | The next day. Empty: none. |
| `planned` | boolean | | True: agreed, drawn filled. False: expected, drawn open. |

Struct `moment`: `at` (core), `label`, `path`. A client leaves out a moment
outside `from` and `to`. The block has no tone and no count. An app should use
it on the page of one item and use the sentence in lists, because a column of
these lines invites comparing. The terminal draws only the summary. Other
uses: maintenance, watering plants, backups.

## 5. Motion

Within a page, items pair by `match`, else by id. Across pages only `match`
pairs (core 4.5). An app gives one item the same `match` on each page.

| Moment | What moves | Where it is built |
|---|---|---|
| A record is ticked | The mark draws itself, with a soft haptic on iPhone. | here |
| A change on the page | Rows move, enter and leave in place. | here |
| Opening a record's page | iPhone: zoom, which core has. Web: view transition. Mac: none, as the platform does not do this. | core |
| A number changes | The digits change in place. | here |
| A rhythm gets a new moment | The ring at `next` fills. | here |

Motion takes 150 to 350 ms, can be interrupted and never delays input. With
"reduce motion" on, moves become short fades. Nothing animates on first load.

The web part needs a small extension of core: wrap the update that shows a new
page in `startViewTransition` and name the paired items.

## 6. Risks

| Threat | Answer |
|---|---|
| A picture path loads a tracker. | Server paths only, as `thumb@1`. |
| Links in `rhythm@1` lead outside. | `path` passes the core 10.1 path rules. |
| Many moments slow a client. | A limit in vocabulary section 13. |
| Pairing shows an item on the wrong page. | Core ignores a repeated key. |

## 7. Left out after review

- `gallery@1`: with initials only it is a grid of coloured circles. It can
  come when an app has real pictures.
- A live reading of typed text: core has no request that reads without
  storing. Until it has, the server reads the line on submit and asks through
  `needs_input` when a name is ambiguous.
- Undo in a message: core notices carry no action.
