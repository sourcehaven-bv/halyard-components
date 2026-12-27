# Design: check a record off, and reach a contact

Status: proposed on 2026-12-23

The Keel mockup ([keel.md](keel.md)) needs two things the
vocabulary does not have:

1. A box before a task in a list that marks the task done. `props.tick`
   (vocabulary 5.3) works only on task items in Markdown. An inline edit of
   type `boolean` (5.2) works only in its own table column.
2. A person's phone numbers, email addresses and other ways to reach them,
   as buttons that open the phone, message or mail app.

## 1. Check action

A block action of kind `submit` on a `record@1` whose `props.check` is a
`check` struct is a **check**. The client draws a box before the record's label.

```json
{"id": "check", "kind": "submit", "label": "Mark done or not done",
 "scope": {"level": "block", "target": {"class": "task"}},
 "props": {"check": {"field": "status", "on": "Done"}}}
```

- **State.** The record has a field with the key `field`. The box is on when
  that field's `value` equals `on`, else off. The text stays readable in the
  outline and in clients that do not know `check`. A record without the
  field has no box, and the client draws the action as a plain one.
- **When it counts.** The block's first check only, and only where the class
  lists its id in `actions` (core 6.3, fail closed). An action with a
  `confirm`, a `form` or `many`, or whose `check` lacks `field` or `on`, is
  drawn as a plain action.
- **Values.** A click sends the action with the block as `subject` and
  `values` `{"done": "true"}` or `{"done": "false"}`: the new state. The
  action has no core `optimistic` kind.
- **Optimism.** The client shows the new state at once. When the outcome is
  not `stored`, it goes back. When it is `stored`, the client keeps the new
  state until the next confirmed page, and then shows what that page says. A
  repeating task that moves to its next date is therefore shown as not done.
  Until the outcome arrives, a second click does nothing.
- **Drawing.** The state is never shown by colour alone. A checked record's
  label MAY be struck through or dimmed. The accessible name of the box is
  the record's label, and its role is a checkbox or toggle. The client
  leaves the check out of the record's menu. When the record leaves the list
  after a tick, focus goes to the next record, else to the one before.
- **Where.** Table rows, dashboard rows, board cards and records on an item
  page. A lens that draws no box there draws the plain action.
- **Bulk.** A bulk selection box (core 6.8) is a different control. When a
  row has both, the selection box comes first.
- **Server.** It reads `values.done`. `true` or `false` sets the state; the
  state already set is stored unchanged. Any other value is refused with
  `invalid` at `/values/done`. Without the value, as from a client that does
  not know `check`, it answers `needs_input` with a page that asks (core
  7.2). It never switches the state by itself, because the user may be
  looking at an old page. It checks the right to change the record as for
  any submit.

## 2. `contact@1`

A block with a person's or company's name and the ways to reach them.

```json
{"id": "reach", "type": "halyard-components.contact@1", "label": "Ada Brandt",
 "props": {"detail": "Head of purchasing, Noordzee Logistics",
  "channels": [
   {"kind": "mobile", "label": "Mobile", "value": "+31 6 5550 0101"},
   {"kind": "email", "label": "Work", "value": "ada@noordzee.example"}]}}
```

The label is the name. The client draws an avatar with the initials.
A client draws at most 20 channels. A `value` longer than 320 characters
(1000 for an address, 2048 for `web`) is drawn as text and opens nothing. It
is never cut, because a cut number is another number. The block belongs on
item pages; the table, board and dashboard lenses do not take it.

The server sends a kind and a value, **not a URL**. The client builds the
address from them and draws a value it cannot build one from as text:

| Kind | Accepted value | Opens |
|---|---|---|
| `phone` | In a number that starts with `+`, one `(0)` is left out. Then spaces, `-`, `.`, `(` and `)` are removed. What remains is an optional `+` and 5 to 15 digits. Anything else refuses it, such as `/` between two numbers, or the `*` and `#` of a network code. Emergency numbers are too short. | `tel:` |
| `mobile` | as `phone` | `tel:` and `sms:` |
| `email` | One `@`; the part before it has only letters, digits and `.`, `_`, `+`, `-`; the part after it is a host name of letters, digits, `-` and `.`, with at least one `.`. So it needs no encoding and cannot add recipients, a subject or a body. | `mailto:` |
| `web` | An `http` or `https` URL as for `fieldLinks`. | the browser |
| `address` | Any text. | the Maps app on Apple platforms, with the text encoded as one query value; text elsewhere |

Only ASCII letters and digits count. An unknown kind is drawn as text.

**Asking first.** `web` follows the field link rule: the client shows the
full address and asks. The others do not ask, unlike a `mailto:` field link.
The reason is that a field link can show one text and open another. Here the
URL is built from the value that stands in the row, so nothing is hidden; and the app that opens
sends or dials only after the user acts there. A button that does not show
its value, such as a round "Call" button, has it in its accessible name, and
the same block shows the row with the value. When a contact has several channels for one button, the
button opens a menu with the label and value of each.

**Fallback.** `halyard.entry@1` with one field per channel.

## 3. Per client

| Client | Check | Contact |
|---|---|---|
| Web | Square checkbox | Avatar, name, detail; one row per channel with its label, the value as a link, and a copy of the value as text. |
| Mac | Square checkbox | As in Contacts: avatar, buttons with symbol and text, then rows. |
| iPhone | Round check as in Reminders | As in Contacts: large avatar, round buttons, then rows. |
| Terminal | The plain action in the block menu; the state is a field. | Fallback. |

## 4. Threat model

| Threat | Mitigation |
|---|---|
| The box sends a change the user may not make. | It is an ordinary declared action: class `actions` lists, fail closed, and the server checks every submit. |
| A page hides what a click does by giving another action the check look. | The accessible name and the box are fixed. An action with `confirm` never becomes a box, so a question cannot be skipped. |
| Two people tick at the same time, or one has an old page. | The submit holds the wanted state. A submit without it never switches; the server asks. |
| Data from one customer record sets off a call, such as a network code or a paid number. | Strict value rules; the dialer shows the number and waits for the user. |
| An email value adds recipients or text. | The rules refuse the characters that would. |
| A value looks like another because of invisible or right-to-left characters. | Phone, email and web refuse them. Address and label are drawn as isolated plain text. |
| A `javascript:` or custom scheme URL. | The server cannot send a URL except for `web`, which allows `http` and `https` only. |
| An address goes to a maps provider. | Only when the user presses it, and only to the platform's own Maps app. The web client sends nothing. |

## 5. Out of scope

Video calls, chat apps, saving a contact to the address book, logging a call
by itself, and swiping a row to check it.

## 6. Review

An independent review on 2026-12-23 led to these changes: the state is a
display value and not a `raw` boolean, which core does not have; a stored
state lasts until the next page; a submit without a value asks; the phone
rule handles `(0)` and refuses `/`; the email rule is narrower; values are
never cut; and the exception to the ask-first rule is explained.
