# App spec: Keel, your people and your promises

Status: proposed on 2026-12-24

Keel is a private app for one person who has people to look after: direct
reports, a manager, colleagues, family and friends. It joins a todo list
with a memory of conversations. It runs as one Halyard server with sample
data; the web, Mac and iPhone clients draw the same pages natively.

## 1. Who uses it and for what

The user leads a small team and also wants to be a good friend and relative.
They open Keel at three moments:

1. **In the morning:** what did I promise, and whom do I speak today?
2. **Five minutes before a conversation:** what did we say last time, what is
   still open, and what do I want to raise?
3. **Right after it:** what did we agree, and who does what?

Three ideas carry the design:

- **A promise has a direction.** A task can be *mine* (I owe someone) or
  *theirs* (I wait for someone). Both show on the person's page.
- **A person has a rhythm.** The user chooses how often they want to speak
  someone. Keel shows when the next time comes, in calm words.
- **A conversation carries over.** What is not discussed or done moves to the
  next one by itself.

## 2. Principles

1. Keel never scores, ranks or compares people. It has no health score, no
   streaks and no totals per person.
2. It does not blame. "Last spoke 5 weeks ago" is a fact; it is not red.
   Danger colours are only for the user's own overdue promises.
3. One tap or key for the common act: tick, add a topic, write a note.
4. Words first. Numbers appear only where they answer a question.
5. A slip is easy to put right: a ticked item stays in reach with its box.
   Deleting asks first and is final.

## 3. Things the app stores

| Thing | Main fields | Belongs to |
|---|---|---|
| Person | name, what they are to me, circle, phones, emails, address, dates to remember, rhythm, pronouns if known | one circle |
| Circle | Direct reports, Work, Family, Friends | |
| Task | title, direction (mine, theirs), status, due date and time, repeat, notes with checklist | optionally one person and one conversation |
| Topic | text, raised by me or them, private or not, state (open, discussed) | one person, until discussed in a conversation |
| Conversation | time, kind (one-to-one, call, coffee, review), notes, topics, promises | one person |
| Goal | title and next step, in the user's words | one person |

Feedback is a private topic: something the user still wants to say. It has no
kinds and no rating.

## 4. Features

**Works** changes the sample data in memory. **Shown** uses fixed data.
**Spec** is only in this document.

| Feature | Mockup |
|---|---|
| Today: conversations, promises due, people to speak soon, dates to remember, in one reading order | Works |
| Quick add that reads a person, day and time from a line such as "call Noor friday 14:00". The message says what was understood. An ambiguous name opens a question | Works |
| Tick off in every list; until the end of the day the same box undoes it | Works |
| Tasks by due date, by person and by direction | Works |
| People by circle, with last and next conversation | Works |
| Person page: reach them, prepare, promises both ways, goals, history | Works |
| Conversation page: topics to tick, notes, new promises, close and carry over | Works |
| Rhythm per person, and "not now" to skip one time | Works |
| Private topics, opened on purpose | Works |
| Calendar by month and week | Works |
| Search over people, tasks and conversations, without private topics | Works |
| Delete everything about one person | Works |
| Export, sync, reminders without names, widgets, lock with Face ID, repeating promises, group conversations, offline use | Spec |

**Carry over.** Closing a conversation moves its open topics to the person's
list. If no next conversation is planned, Keel proposes a date from the
rhythm, and the user may leave it open. Promises are never moved or changed.

**Empty states.** Today without anything planned says so in one sentence and
offers to add a person. A person without history shows only how to reach them
and the first topic to add.

## 5. Screens

| Path | Screen |
|---|---|
| `/` | Today |
| `/people`, `/people/{id}` | People, person |
| `/people/{id}/private` | Private topics of a person, on a page of their own |
| `/talks/{id}` | Conversation: before, during and after are one page |
| `/tasks`, `/tasks/{id}` | Tasks, task |
| `/calendar` | Calendar |
| `/search`, `/about` | Search, and what Keel is |
| `/tasks/new`, `/people/{id}/edit` and the like | Forms |

The phone tabs are Today, People, Tasks, Menu and Search.

## 6. Look and feel

**Where it is used.** On a phone, standing, five minutes before a talk; on a
Mac, with the notes beside a video call. So it follows the light or dark
setting of the device, and the text comes before the tools.

**Idea: a day book, not a dashboard.** Today opens with one written sentence,
such as "You speak Noor at 14:00 and promised three things." Under it the day
runs in order. There are no cards with large numbers and no grid of boxes.

| Part | Choice |
|---|---|
| Colour | One seed, `#1E6B5C`: the green of copper paint on a hull below the waterline. Only for the main action, the selection and the "now" line. Everything else is neutral. |
| Faces | The only other colour on most screens. A person has the same colour everywhere. |
| Type | The system face. The opening sentence and conversation notes use the system serif (New York on Apple, `ui-serif` on the web), because they are the user's own words. |
| Space | Groups are kept apart by space and a heading, not by boxes or lines around them. |
| Words | Full, calm sentences. "In 2 days", not "D-2". No exclamation marks. |

**Rows.** A row has a title and at most one line under it, in the same column
as the title. What does not fit is on the item's page; nothing is cut off at
the edge of the screen. A mark such as a dot appears only when it says
something.

**One authored moment: closing a conversation.** Open topics and promises
slide together into a card for the next date, the ring on the rhythm line
fills, and one sentence says what carries over. All other motion is quick
feedback, as in [people-and-motion.md](people-and-motion.md).

## 7. Threat model

The mockup holds invented people only, has no sign-in and forgets everything
on stop. Its technical rules: loopback only, a
`Host` check, JSON submits only, `server.Check` plus bounds on every value,
`stale` on old values, limits on size and number, no content in logs.

A real Keel holds private notes about other people. That adds:

| Threat | Answer |
|---|---|
| Someone looks over the shoulder, or at a shared screen in a one-to-one. | Other pages carry only a count, such as "1 private topic". The text is sent only for the private page itself, and never appears in Today, search or messages. |
| The app switcher, a screen recording or a prefetch shows private text. | The real app covers its window in the switcher and does not prefetch private pages. |
| Notes on a report's health, faith or family (special personal data, GDPR article 9). | No field asks for it. The private page asks to write what you want to say to somebody, not what you think of them. A real app gives such advice at the notes too. |
| Notes are used as a secret personnel file. | Marking a note private does not solve this. A report may have a legal right to see notes about them, and the employer may be responsible for them. This needs legal advice before real use. |
| Data on a person stays after deletion, in notes on others, backups or a search index. | The delete question says that mentions in other notes stay. A real app also clears indexes, and backups after a set time. |
| Sync copies private notes to a work calendar or address book. | Sync covers names, dates and times only. |
| Notes are kept too long. | A real app asks after a set time, and when somebody leaves the circle, whether to delete. |
| An employer's administrator reads family notes, or the reverse. | One owner. Work and personal circles are separable in export and deletion. |
| Names leak in URLs, notifications or logs. | Paths hold ids. The exception is an ambiguous quick add: the question holds the typed line in its query. Search words are in the query and are never logged; a real app sends them in the body. A notification says "A conversation at 14:00" unless the user allows names. |
| Quick add misreads a line and links the wrong person. | The message states the reading and the task can be changed at once. An ambiguous name is asked, never guessed. |
| Another program on the computer reads the mockup. | It can: there is no sign-in. This is acceptable only because the people are invented. |
| A device is lost. | Device encryption, and a lock on opening. |

## 8. Out of scope

Shared agendas with the other person, team accounts, performance ratings,
Windows, Android and a separate iPad layout.

## 9. Review

An independent review on 2026-12-24 removed goals with states, kinds of
feedback, the look back page and undo in messages. It moved private topics to
their own page and added the rules on carry over and empty states.
