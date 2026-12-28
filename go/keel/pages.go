package keel

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	halyard "github.com/sourcehaven-bv/halyard/go"
	"github.com/sourcehaven-bv/halyard/go/domain/baseline"
	"github.com/sourcehaven-bv/halyard/go/domain/page"
	"github.com/sourcehaven-bv/halyard/go/server"

	"github.com/sourcehaven-bv/halyard-components/go/vocab"
)

const (
	menuPath   = "/menu"
	searchPath = "/search"
	sampleNote = "This is a mockup. The people in it are invented, and changes are lost when the server stops."
)

// views builds the pages from the store. It changes nothing.
type views struct{ *store }

// page builds the page at path.
func (s views) page(path string) (*halyard.Page, error) {
	if len(path) > maxPath {
		return nil, server.ErrNotFound
	}
	u, err := url.Parse(path)
	if err != nil {
		return nil, server.ErrNotFound
	}
	var b *builder
	switch u.Path {
	case "/":
		b = s.todayPage(path)
	case menuPath:
		b = s.menu(path)
	case "/people":
		b = s.peoplePage(path)
	case "/tasks":
		b = s.taskTable(path, u)
	case "/calendar":
		b = s.calendar(path, u)
	case searchPath:
		b = s.search(path, u)
	case "/about":
		b = s.about(path)
	case "/tasks/new":
		b = s.taskForm(path, nil, u)
	case "/people/new":
		b = s.personForm(path, nil)
	case "/talks/new":
		b = s.talkForm(path, nil, u)
	default:
		b = s.thingPage(path, u)
	}
	if b == nil {
		return nil, server.ErrNotFound
	}
	return b.build()
}

// thingPage builds /<kind>/<id> and the pages under it.
func (s views) thingPage(path string, u *url.URL) *builder {
	parts := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
	if len(parts) < 2 {
		return nil
	}
	rest := strings.Join(parts[2:], "/")
	switch parts[0] {
	case "tasks":
		if t := s.task(parts[1]); t != nil {
			switch rest {
			case "":
				return s.taskItem(path, t)
			case "edit":
				return s.taskForm(path, t, u)
			}
			return s.taskAsk(path, t, rest)
		}
	case "people":
		if p := s.person(parts[1]); p != nil {
			switch rest {
			case "":
				return s.personPage(path, p)
			case "private":
				return s.privatePage(path, p)
			case "edit":
				return s.personForm(path, p)
			}
		}
	case "topics":
		if t := s.topic(parts[1]); t != nil && rest == "done" {
			return topicAsk(path, t)
		}
	case "talks":
		if t := s.talk(parts[1]); t != nil {
			switch rest {
			case "":
				return s.talkPage(path, t)
			case "edit":
				return s.talkForm(path, t, u)
			case "close":
				return s.closeForm(path, t)
			}
		}
	}
	return nil
}

func (s views) menu(path string) *builder {
	b := newPage(path, "Keel", vocab.TypeNavV1)
	entry := func(id, label, to, ic string, badge int, isMain bool) *page.Node {
		a := open("go-"+id, label, to, onBlock(id))
		if isMain {
			a = primary(a)
		}
		b.act(a)
		r := vocab.RecordV1{}
		if badge > 0 {
			r.Fields = []baseline.Field{field("badge", "Due", fmt.Sprint(badge))}
		}
		return block(halyard.Block{ID: id, Type: vocab.TypeRecordV1, Label: label, Decor: icon(ic), Props: r.Encode()})
	}
	due := len(s.tasksBy(func(t *task) bool { return t.open() && t.whose == mine && t.due != "" && t.due <= s.today() }))
	b.add(section("sec:main", "",
		entry("today", "Today", "/", "star", 0, false),
		entry("people", "People", "/people", "users", 0, true),
		entry("tasks", "Tasks", "/tasks", "list", due, true),
		entry("calendar", "Calendar", "/calendar", "calendar", 0, false)))
	for _, c := range circles {
		n := section("sec:"+strings.ToLower(strings.ReplaceAll(c, " ", "-")), c)
		for _, p := range s.inCircle(c) {
			id := "menu:" + p.id
			b.act(open("go-"+p.id, p.name, "/people/"+p.id, onBlock(id)))
			n.Children = append(n.Children, block(halyard.Block{ID: id, Type: vocab.TypeRecordV1, Label: p.name, Decor: append(icon("user"), vocab.Face(p.name, "")), Props: vocab.RecordV1{}.Encode()}))
		}
		if len(n.Children) > 0 {
			b.add(n)
		}
	}
	b.add(section("sec:app", "App", entry("about", "About Keel", "/about", "document", 0, false)))
	// The quick actions of the app: at most three (vocabulary 21).
	b.act(primary(ask("new-task", "New task", "/tasks/new", onPage)),
		primary(ask("new-talk", "Plan a conversation", "/talks/new", onPage)),
		primary(ask("new-person", "Add a person", "/people/new", onPage)))
	return b
}

func (s views) inCircle(c string) []*person {
	return filter(s.people, func(p *person) bool { return p.circle == c })
}

// lead is the opening sentence of an agenda.
func lead(sentence string) *page.Node { return text("lead", "", sentence) }

func (s views) todayPage(path string) *builder {
	b := newPage(path, "Today", vocab.TypeAgendaV1)
	today := s.today()
	talks := s.talksBy(func(t *talk) bool { return t.day == today && !t.closed })
	late := s.tasksBy(s.overdue)
	due := s.tasksBy(func(t *task) bool { return t.open() && t.due == today && t.whose == mine })
	theirDue := s.tasksBy(func(t *task) bool { return t.open() && t.whose == theirs && t.due != "" && t.due <= today })
	doneNow := s.tasksBy(func(t *task) bool { return !t.open() && day(t.doneAt.In(s.now().Location())) == today })

	b.add(lead(s.opening(talks, len(late)+len(due))))
	b.add(form("form:add", "Add something", nil, input("Add something", baseline.InputV1{Name: "title", Required: true, MaxLength: maxTitle,
		Placeholder: "Add “Call Noor friday 14:00”"})))
	b.act(formSubmit("add", "Add", "form:add"))

	// The day in order: what has a time by its time, then the rest.
	type slot struct {
		key string
		n   *page.Node
	}
	var slots []slot
	for _, t := range talks {
		p := s.person(t.person)
		slots = append(slots, slot{when(t.day, t.time), s.talkRow(t, p.name, field("kind", "", t.kind), field("topics", "", s.toDiscuss(p)))})
	}
	for _, t := range due {
		slots = append(slots, slot{when(t.due, t.time), s.dayRow(t)})
	}
	slices.SortStableFunc(slots, func(a, c slot) int { return cmp.Compare(a.key, c.key) })
	var dayRows []*page.Node
	for _, x := range slots {
		dayRows = append(dayRows, x.n)
	}
	rows := func(id, label string, ts []*task, ns ...*page.Node) {
		for _, t := range ts {
			ns = append(ns, s.dayRow(t))
		}
		if len(ns) > 0 {
			b.add(quiet(id, label, ns...))
		}
	}
	var waitClose []*page.Node
	for _, t := range s.talksBy(s.late) {
		waitClose = append(waitClose, s.talkRow(t, s.nameOf(t.person), field("kind", "", t.kind), field("day", "", upper(s.said(t.day))+", not closed yet")))
	}
	rows("g:late", "Still open", late, waitClose...)
	if len(dayRows) > 0 {
		b.add(quiet("g:day", s.now().Format("Monday 2 January"), dayRows...))
	}
	rows("g:theirs", "Waiting for", theirDue)
	rows("g:done", "Done today", doneNow)

	aside := markup(halyard.Markup{ID: "aside", Kind: vocab.TypeAsideV1})
	var soon, dates []*page.Node
	for _, p := range s.people {
		if s.soon(p) {
			soon = append(soon, s.personRow(p, clSoon, field("last", "", s.lastSpoke(p))))
		}
	}
	birthdays := filter(s.people, func(p *person) bool { d := s.birthdayNext(p); return d != "" && s.daysTo(d) <= 21 })
	slices.SortFunc(birthdays, func(a, c *person) int { return cmp.Compare(s.birthdayNext(a), s.birthdayNext(c)) })
	for _, p := range birthdays {
		d := s.birthdayNext(p)
		dates = append(dates, block(halyard.Block{ID: "date:" + p.id, Type: vocab.TypeRecordV1, Label: p.first() + "'s birthday", Class: "date",
			Props: vocab.RecordV1{Fields: []baseline.Field{dateField("on", "", s.human(d), d)}}.Encode()}))
	}
	if len(soon) > 0 {
		aside.Children = append(aside.Children, quiet("g:soon", "Good to speak soon", soon...))
		b.act(open("open-soon", "Open", "/people/{id}", onClass(clSoon)), ask("plan-soon", "Plan a conversation", "/talks/new?person={id}", onClass(clSoon)),
			submit("not-now", "Not now", onClass(clSoon), "notNow"))
		b.Classes[clSoon] = halyard.Class{Actions: []string{"not-now"}}
	}
	if len(dates) > 0 {
		aside.Children = append(aside.Children, quiet("g:dates", "To remember", dates...))
		b.Classes["date"] = halyard.Class{}
	}
	if len(aside.Children) > 0 {
		b.add(aside)
	}
	b.taskActions()
	b.talkActions()
	b.act(keyed(ask("new-talk", "Plan a conversation", "/talks/new", onPage), "n"))
	return b
}

// quiet is a group without a count: a number says little about a day.
func quiet(id, label string, children ...*page.Node) *page.Node {
	return markup(halyard.Markup{ID: id, Kind: vocab.TypeGroupV1, Label: label, Props: vocab.GroupV1{Count: -1}.Encode()}, children...)
}

// opening says the day in one or two sentences.
func (s views) opening(talks []*talk, promises int) string {
	var who []string
	for _, t := range talks {
		who = append(who, s.person(t.person).first()+at(t.time))
	}
	switch {
	case len(s.people) == 0:
		return "Keel starts with a person. Add someone you want to stay close to."
	case len(who) == 0 && promises == 0:
		return "Nothing is planned today."
	case len(who) == 0:
		return "You have " + count(promises, "promise", "promises") + " to keep today."
	case promises == 0:
		return "You speak " + join(who...) + "."
	}
	return "You speak " + join(who...) + ", and have " + count(promises, "promise", "promises") + " to keep."
}

func (s views) toDiscuss(p *person) string {
	if n := len(s.openTopics(p, false)); n > 0 {
		return upper(count(n, "topic", "topics"))
	}
	return ""
}

func (s views) lastSpoke(p *person) string {
	past := s.pastTalks(p)
	if len(past) == 0 {
		return "Not spoken yet"
	}
	return "Last spoke " + s.said(past[0].day)
}

func (s views) peoplePage(path string) *builder {
	b := newPage(path, "People", vocab.TypeAgendaV1)
	for _, c := range circles {
		var rows []*page.Node
		for _, p := range s.inCircle(c) {
			next := ""
			if t := s.nextTalk(p); t != nil {
				next = "You speak " + s.said(t.day) + at(t.time)
			} else if t := s.unclosed(p); t != nil {
				next = "The conversation of " + strings.TrimPrefix(s.said(t.day), "on ") + " is not closed yet"
			}
			nf := field("next", "", next)
			if next == "" {
				nf = field("last", "", s.lastSpoke(p))
			}
			rows = append(rows, s.personRow(p, clPerson, field("role", "", p.role), nf))
		}
		if len(rows) > 0 {
			b.add(quiet("circle:"+strings.ToLower(strings.ReplaceAll(c, " ", "-")), c, rows...))
		}
	}
	if len(s.people) == 0 {
		b.add(lead("Add the first person you want to stay close to."))
	}
	b.personActions()
	b.act(keyed(ask("new-person", "Add a person", "/people/new", onPage), "n"))
	return b
}

func (s views) rhythmBlock(p *person) *page.Node {
	from := addDays(s.today(), -max(35, 5*max(p.every, 7)))
	to := addDays(s.today(), max(10, p.every+3))
	r := vocab.RhythmV1{Summary: s.rhythmText(p), From: from, To: to, Next: s.expected(p)}
	if n := s.nextTalk(p); n != nil {
		r.Next, r.Planned = n.day, true
		if n.day > r.To {
			r.To = addDays(n.day, 3)
		}
	} else if r.Next != "" && r.Next < s.today() {
		r.Next = s.today()
	}
	// The newest ones count when there are more than a client draws.
	past := s.pastTalks(p)
	past = past[:min(len(past), maxMoments)]
	slices.Reverse(past)
	for _, t := range past {
		if t.day >= from {
			r.Moments = append(r.Moments, vocab.Moment{At: t.day, Label: t.kind, Path: "/talks/" + t.id})
		}
	}
	return block(halyard.Block{ID: p.id + ":rhythm", Type: vocab.TypeRhythmV1, Props: r.Encode()})
}

func (s views) personPage(path string, p *person) *builder {
	b := newPage(path, p.name, vocab.TypeAgendaV1)
	b.Subject = p.id
	var cs []vocab.Channel
	for _, c := range []vocab.Channel{{Kind: vocab.ChannelKindMobile, Label: "Mobile", Value: p.mobile}, {Kind: vocab.ChannelKindPhone, Label: "Phone", Value: p.phone},
		{Kind: vocab.ChannelKindEmail, Label: "Email", Value: p.email}, {Kind: vocab.ChannelKindAddress, Label: "Address", Value: p.address}} {
		if c.Value != "" {
			cs = append(cs, c)
		}
	}
	b.add(block(halyard.Block{ID: p.id, Type: vocab.TypeContactV1, Label: p.name, Class: "self", V: tokens(p.fields()), Match: p.id,
		Decor: []halyard.Decoration{vocab.Face(p.name, "")}, Props: vocab.ContactV1{Detail: p.role, Channels: cs}.Encode()}))
	b.Classes["self"] = halyard.Class{}

	conv := quiet("g:rhythm", "Conversations", s.rhythmBlock(p))
	for _, n := range []*talk{s.unclosed(p), s.nextTalk(p)} {
		if n == nil {
			continue
		}
		conv.Children = append(conv.Children, record(n.id, n.kind+" "+s.said(n.day)+at(n.time), clTalk, n.fields(), vocab.RecordV1{Fields: shown(field("topics", "", s.toDiscuss(p)))}))
	}
	b.add(conv)

	topics := quiet("g:topics", "To discuss")
	for _, t := range s.openTopics(p, false) {
		topics.Children = append(topics.Children, s.topicRow(p, t, false))
	}
	topics.Children = append(topics.Children, s.privateRow(b, p, false)...)
	topics.Children = append(topics.Children, topicForm())
	b.add(topics)

	for _, g := range []struct{ id, label, whose string }{{"g:mine", "You promised", mine}, {"g:theirs", p.first() + " promised", theirs}} {
		n := quiet(g.id, g.label)
		for _, t := range s.tasksBy(func(t *task) bool { return t.person == p.id && t.whose == g.whose && s.fresh(t) }) {
			n.Children = append(n.Children, s.taskRow(t, false))
		}
		if len(n.Children) > 0 {
			b.add(n)
		}
	}

	var past []*page.Node
	for _, t := range s.pastTalks(p) {
		past = append(past, record(t.id, s.human(t.day), clTalk, t.fields(), vocab.RecordV1{Text: firstSentence(t.notes)}))
	}
	if len(past) > 0 {
		b.add(quiet("g:past", "Before", past...))
	}

	aside := markup(halyard.Markup{ID: "aside", Kind: vocab.TypeAsideV1})
	if p.goal != "" {
		aside.Children = append(aside.Children, quiet("g:goal", "Working towards", block(halyard.Block{ID: p.id + ":goal", Type: vocab.TypeRecordV1, Label: p.goal, Class: "fact",
			Props: vocab.RecordV1{Text: p.goalNext}.Encode()})))
	}
	if d := s.birthdayNext(p); d != "" {
		aside.Children = append(aside.Children, quiet("g:dates", "To remember", block(halyard.Block{ID: p.id + ":birthday", Type: vocab.TypeRecordV1, Label: "Birthday", Class: "fact",
			Props: vocab.RecordV1{Fields: []baseline.Field{dateField("on", "", s.human(d), d)}}.Encode()})))
	}
	if len(aside.Children) > 0 {
		b.add(aside)
		b.Classes["fact"] = halyard.Class{}
	}

	b.taskActions()
	b.talkActions()
	b.topicActions(false)
	b.act(primary(ask("plan", "Plan a conversation", "/talks/new?person="+p.id, onPage)), ask("promise", "Add a promise", "/tasks/new?person="+p.id, onPage),
		keyed(ask("edit", "Edit", "/people/"+p.id+"/edit", onPage), "e"),
		formSubmit("add-topic", "Add", "form:topic"))
	del := remove("everything about "+p.name, "name")
	del.Confirm = "Delete " + p.name + " with all conversations, topics and promises? Notes about other people can still mention this name. This cannot be undone."
	b.act(del)
	return b
}

func topicForm() *page.Node {
	return form("form:topic", "Add a topic", nil, input("Add a topic", baseline.InputV1{Name: "text", Required: true, MaxLength: maxTitle, Placeholder: "Add a topic"}))
}

// privateRow links to the private topics of p. It carries their number
// and never their text (spec section 7).
func (s views) privateRow(b *builder, p *person, lock bool) []*page.Node {
	if find(s.topics, func(t *topic) bool { return t.person == p.id && t.private }) == nil {
		return nil
	}
	label := "Private topics"
	if n := len(s.openTopics(p, true)); n > 0 {
		label = upper(count(n, "private topic", "private topics"))
	}
	b.act(open("open-private", "Open", "/people/"+p.id+"/private", onClass(clLink)))
	b.Classes[clLink] = halyard.Class{}
	var d []halyard.Decoration
	if lock {
		d = icon("lock")
	}
	return []*page.Node{block(halyard.Block{ID: "private", Type: vocab.TypeRecordV1, Label: label, Class: clLink,
		Decor: d, Props: vocab.RecordV1{}.Encode()})}
}

func (s views) privatePage(path string, p *person) *builder {
	b := newPage(path, "Private", vocab.TypeAgendaV1)
	b.Subject = p.id
	b.add(lead("Only you see this. Write what you want to say to " + p.first() + ", not what you think of " + p.first() + "."))
	tick := s.openTalk(p) != nil
	g, said := quiet("g:topics", "Still to say"), quiet("g:said", "Said before")
	for _, t := range s.topics {
		if t.person != p.id || !t.private {
			continue
		}
		// A topic stays in its place until its conversation is closed, so the box can undo it.
		if k := s.talk(t.talk); k != nil && k.closed {
			said.Children = append(said.Children, s.topicRow(p, t, false))
		} else {
			g.Children = append(g.Children, s.topicRow(p, t, tick))
		}
	}
	g.Children = append(g.Children, topicForm())
	b.add(g)
	if len(said.Children) > 0 {
		b.add(said)
	}
	b.topicActions(tick)
	b.act(submit("share-topic", "Move to the shared topics", onClass(clTopic), "private"), formSubmit("add-private-topic", "Add", "form:topic"))
	c := b.Classes[clTopic]
	c.Actions = append(c.Actions, "share-topic")
	b.Classes[clTopic] = c
	return b
}

// talkPage is a conversation before, during and after it.
func (s views) talkPage(path string, t *talk) *builder {
	p := s.person(t.person)
	b := newPage(path, t.kind+" with "+p.first(), vocab.TypeAgendaV1)
	b.Subject = t.id
	// The opening carries the tokens of the conversation, so a delete or a reopen of an old page is stale.
	opening := lead(s.talkOpening(t, p))
	opening.Block.ID, opening.Block.V = t.id, tokens(t.fields())
	b.add(opening)

	topics := quiet("g:topics", "To discuss")
	if t.closed {
		topics.Markup.Label = "Discussed"
	}
	for _, o := range s.topics {
		if o.person == p.id && !o.private && (o.talk == t.id || !t.closed && o.talk == "") {
			topics.Children = append(topics.Children, s.topicRow(p, o, !t.closed))
		}
	}
	if !t.closed {
		topics.Children = append(topics.Children, s.privateRow(b, p, true)...)
		topics.Children = append(topics.Children, topicForm())
	}
	if len(topics.Children) > 0 {
		b.add(topics)
	}

	open := quiet("g:open", "Open promises")
	made := quiet("g:made", "Agreed")
	for _, x := range s.tasksBy(func(x *task) bool { return x.person == p.id }) {
		n := s.taskRow(x, false)
		who := "You"
		if x.whose == theirs {
			who = p.first()
		}
		r, _, _ := vocab.DecodeRecordV1(n.Block.Props)
		r.Fields = append([]baseline.Field{field("who", "", who)}, r.Fields...)
		n.Block.Props = r.Encode()
		switch {
		case x.talk == t.id:
			made.Children = append(made.Children, n)
		case s.fresh(x) && !t.closed:
			open.Children = append(open.Children, n)
		}
	}
	if len(open.Children) > 0 {
		b.add(open)
	}
	if !t.closed {
		made.Children = append(made.Children, form("form:promise", "Add a promise", nil,
			input("Add a promise", baseline.InputV1{Name: "title", Required: true, MaxLength: maxTitle, Placeholder: "Add “Send the plan friday”"}),
			input("Whose", baseline.InputV1{Name: "whose", Input: "choice", Value: mine, Required: true, Choices: whoseChoices(p)})))
	}
	if len(made.Children) > 0 {
		b.add(made)
	}

	switch {
	case !t.closed:
		b.add(quiet("g:notes", "Notes", form("form:notes", "Notes", tokens(t.fields()),
			block(halyard.Block{ID: "in:notes", Type: baseline.TypeInputV1, Label: "Notes",
				Props: baseline.InputV1{Name: "notes", Input: "longtext", Value: t.notes, MaxLength: maxText, Placeholder: "What did you talk about?"}.Encode()}))))
	case t.notes != "":
		b.add(quiet("g:notes", "Notes", text("notes", "", t.notes)))
	}

	aside := markup(halyard.Markup{ID: "aside", Kind: vocab.TypeAsideV1})
	aside.Children = append(aside.Children, quiet("g:person", "With", s.personRow(p, clPerson, field("role", "", p.role))))
	if i := slices.IndexFunc(s.pastTalks(p), func(x *talk) bool { return x.day < t.day }); i >= 0 {
		last := s.pastTalks(p)[i]
		aside.Children = append(aside.Children, quiet("g:last", "Last time", record(last.id, s.human(last.day), clTalk, last.fields(), vocab.RecordV1{Text: last.notes})))
	}
	b.add(aside)

	b.taskActions()
	b.talkActions()
	b.personActions()
	b.topicActions(!t.closed)
	base := "/talks/" + t.id
	if t.closed {
		b.act(submit("reopen", "Open again", onPage, "closed"))
	} else {
		b.act(primary(ask("close", "Close the conversation", base+"/close", onPage)), formSubmit("add-topic", "Add", "form:topic"),
			formSubmit("add-promise", "Add", "form:promise"), autosave(formSubmit("notes", "Save notes", "form:notes", "notes")))
	}
	b.act(keyed(ask("edit", "Change the time", base+"/edit", onPage), "e"), remove("this conversation", "day"))
	return b
}

func whoseChoices(p *person) []baseline.Choice {
	name := "Someone else"
	if p != nil {
		name = p.first()
	}
	return []baseline.Choice{{Value: mine, Label: "Me"}, {Value: theirs, Label: name}}
}

func (s views) talkOpening(t *talk, p *person) string {
	if t.closed {
		out := "You spoke " + s.said(t.day) + "."
		if n := s.nextTalk(p); n != nil {
			out += " The next time is " + strings.TrimPrefix(s.said(n.day), "on ") + at(n.time) + "."
		}
		return out
	}
	out := upper(s.said(t.day)) + at(t.time) + "."
	n, left := len(s.openTopics(p, false)), len(s.promises(p, mine))
	switch {
	case n > 0 && left > 0:
		return out + " " + upper(count(n, "topic", "topics")) + " to discuss, and you still have " + count(left, "promise", "promises") + " open."
	case n > 0:
		return out + " " + upper(count(n, "topic", "topics")) + " to discuss."
	case left > 0:
		return out + " You still have " + count(left, "promise", "promises") + " open."
	}
	return out + " What would you like to ask " + p.first() + "?"
}

var dueGroups = []string{"Still open", "Today", "This week", "Later", "No date", "Done"}

func (s views) dueGroup(t *task) string {
	n := s.daysTo(t.due)
	switch {
	case !t.open():
		return "Done"
	case t.due == "":
		return "No date"
	case n < 0:
		return "Still open"
	case n == 0:
		return "Today"
	case n < 7:
		return "This week"
	}
	return "Later"
}

func (s views) taskTable(path string, u *url.URL) *builder {
	b := newPage(path, "Tasks", vocab.TypeTableV1)
	b.Props = columns("due", "Due", "person", "Person", "whose", "Whose")
	b.toolbar(u, searchInput(u, "Search tasks"), filterInput(u, "whose", "Whose", []string{mine, theirs}), filterInput(u, "status", "Status", []string{todo, done}))
	query := u.Query()
	q := wanted(query)
	ts := s.tasksBy(func(t *task) bool {
		if len(query["status"]) == 0 && !s.fresh(t) {
			return false
		}
		return picked(query, "whose", t.whose) && picked(query, "status", t.status) && matches(q, t.title, s.nameOf(t.person), t.notes)
	})
	for _, g := range dueGroups {
		var rows []*page.Node
		for _, t := range ts {
			if s.dueGroup(t) == g {
				n := s.taskRow(t, true)
				r := vocab.RecordV1{Fields: []baseline.Field{dateField("due", "Due", s.dueText(t), t.due), field("person", "Person", s.nameOf(t.person)),
					field("whose", "Whose", t.whose), field("status", "Status", t.status)}}
				n.Block.Props = r.Encode()
				rows = append(rows, n)
			}
		}
		if len(rows) > 0 {
			b.add(group("due:"+strings.ToLower(strings.ReplaceAll(g, " ", "-")), g, "", rows...))
		}
	}
	b.add(form("form:add", "Add a task", nil, input("Add a task", baseline.InputV1{Name: "title", Required: true, MaxLength: maxTitle, Placeholder: "Add “Call Noor friday 14:00”"})))
	b.taskActions()
	c := b.Classes[clTask]
	c.Edit = []string{"due"}
	b.Classes[clTask] = c
	b.act(formSubmit("add", "Add", "form:add"), cellEdit(clTask, "due", "Change due date", vocab.Edit{Input: vocab.EditInputDate}),
		keyed(ask("new-task", "New task", "/tasks/new", onPage), "n"))
	return b
}

func (s views) taskItem(path string, t *task) *builder {
	b := newPage(path, t.title, vocab.TypeItemV1)
	b.Subject = t.id
	n := s.taskRow(t, true)
	n.Block.Props = vocab.RecordV1{Fields: append([]baseline.Field{field("status", "Status", t.status)},
		shown(field("whose", "Whose", t.whose), dateField("due", "Due", s.dueText(t), t.due))...)}.Encode()
	b.add(n)
	if t.notes != "" {
		plain := strings.NewReplacer("- [x] ", "Done: ", "- [ ] ", "To do: ", "**", "").Replace(t.notes)
		b.add(section("sec:notes", "Notes", block(halyard.Block{ID: t.id + ":notes", Type: vocab.TypeTextV1, Class: "notes",
			V: map[string]string{"notes": token(t.notes)}, Props: vocab.TextV1{Text: plain, Markdown: t.notes}.Encode()})))
		b.Classes["notes"] = halyard.Class{Actions: []string{"tick"}}
		tick := submit("tick", "Tick an item", onClass("notes"), "notes")
		tick.Props = halyard.Props{"tick": true}
		b.act(tick)
	}
	if p := s.person(t.person); p != nil {
		b.add(section("sec:person", "With", s.personRow(p, clPerson, field("role", "", p.role))))
		b.personActions()
	}
	if k := s.talk(t.talk); k != nil {
		b.add(section("sec:talk", "Agreed in", s.talkRow(k, k.kind+", "+s.human(k.day))))
		b.talkActions()
	}
	b.Classes[clTask] = halyard.Class{Actions: []string{"done"}, Edit: []string{"due"}}
	b.act(keyed(primary(ask("edit", "Edit", "/tasks/"+t.id+"/edit", onPage)), "e"), check("done", "Mark as done", clTask, "status", done), remove("this task", "title"),
		ask("ask-due", "Change due date", "/tasks/"+t.id+"/edit/due", halyard.Scope{Level: halyard.LevelField, Field: "due", Target: &halyard.Target{ID: t.id}}))
	return b
}

func (s views) calendar(path string, u *url.URL) *builder {
	b := newPage(path, "Calendar", vocab.TypeCalendarV1)
	view := "month"
	if u.Query().Get("view") == "week" {
		view = "week"
	}
	anchor, ok := parseDay(u.Query().Get("anchor"))
	if !ok || anchor.Year() < 2000 || anchor.Year() > 2100 {
		anchor, _ = parseDay(s.today())
	}
	b.Props = vocab.CalendarV1{View: view, Anchor: day(anchor)}.Encode()
	month := time.Date(anchor.Year(), anchor.Month(), 1, 0, 0, 0, 0, time.UTC)
	from, to := month.AddDate(0, 0, -7), month.AddDate(0, 1, 7)
	prev, next := month.AddDate(0, -1, 0), month.AddDate(0, 1, 0)
	if view == "week" {
		from, to = anchor.AddDate(0, 0, -7), anchor.AddDate(0, 0, 7)
		prev, next = from, to
	}
	b.add(form("form:period", "Period", nil,
		input("View", baseline.InputV1{Name: "view", Input: "choice", Value: view, Choices: []baseline.Choice{{Value: "month", Label: "Month"}, {Value: "week", Label: "Week"}}}),
		input("Date", baseline.InputV1{Name: "anchor", Input: "date", Value: day(anchor)})))
	period := open("period", "Period", "/calendar", onMarkup("form:period"))
	period.Form = "form:period"
	b.act(period, keyed(open("prev", "Previous", "/calendar?view="+view+"&anchor="+day(prev), onPage), "["),
		keyed(open("next", "Next", "/calendar?view="+view+"&anchor="+day(next), onPage), "]"),
		keyed(ask("new-talk", "Plan a conversation", "/talks/new", onPage), "n"))
	for _, class := range []string{clTalk, clTask} {
		drag := submit("move-"+class, "Move", halyard.Scope{Level: halyard.LevelGesture, Gesture: halyard.GestureDrag,
			Target: &halyard.Target{Selector: map[string]string{"class": class}}}, "start", "end")
		drag.Optimistic = vocab.OptimisticSpan
		drag.Props = halyard.Props{"drag": vocab.Drag{Axis: "time", Mode: vocab.DragModeMove}.Encode()}
		b.act(drag)
		b.Classes[class] = halyard.Class{Actions: []string{"move-" + class}}
	}
	in := func(d string) bool { return d >= day(from) && d <= day(to) }
	for _, t := range s.talksBy(func(t *talk) bool { return in(t.day) }) {
		sp := s.span(t.day, t.time, t.minutes)
		b.add(record(t.id, s.nameOf(t.person), clTalk, t.fields(), vocab.RecordV1{Span: &sp}))
	}
	for _, t := range s.tasksBy(func(t *task) bool { return in(t.due) && t.open() }) {
		sp := s.span(t.due, t.time, 15)
		b.add(record(t.id, t.title, clTask, t.fields(), vocab.RecordV1{Span: &sp, Fields: shown(field("person", "Person", s.nameOf(t.person)))}))
	}
	b.act(open("open-talk", "Open", "/talks/{id}", onClass(clTalk)), open("open-task", "Open", "/tasks/{id}", onClass(clTask)))
	return b
}

// span is a day, or a time and a number of minutes.
func (s views) span(d, clock string, minutes int) vocab.Span {
	if clock == "" {
		t, _ := parseDay(d)
		return vocab.Period{Start: t, End: t, DateOnly: true}.Span()
	}
	st, _ := time.ParseInLocation("2006-01-02 15:04", d+" "+clock, s.now().Location())
	return vocab.Period{Start: st, End: st.Add(time.Duration(minutes) * time.Minute)}.Span()
}

// search looks in people, tasks, topics and conversations. Private topics
// are left out (spec section 7).
func (s views) search(path string, u *url.URL) *builder {
	b := newPage(path, "Search", vocab.TypeTableV1)
	b.Props = columns("detail", "Details")
	b.toolbar(u, searchInput(u, "Search people, promises and conversations"))
	q := wanted(u.Query())
	if q == "" {
		return b
	}
	row := func(id, label, class, detail string, decor ...halyard.Decoration) *page.Node {
		return block(halyard.Block{ID: id, Type: vocab.TypeRecordV1, Label: label, Class: class, Decor: decor, Match: id,
			Props: vocab.RecordV1{Fields: []baseline.Field{field("detail", "Details", detail)}}.Encode()})
	}
	var ps, ts, ks []*page.Node
	for _, p := range s.people {
		if matches(q, p.name, p.role, p.goal) {
			ps = append(ps, row(p.id, p.name, clPerson, p.role, vocab.Face(p.name, "")))
		}
	}
	for _, t := range s.tasksBy(func(t *task) bool { return matches(q, t.title, t.notes, s.nameOf(t.person)) }) {
		ts = append(ts, row(t.id, t.title, clTask, join(s.nameOf(t.person), s.dueText(t))))
	}
	for _, k := range s.talksBy(func(k *talk) bool {
		said := []string{k.notes, s.nameOf(k.person)}
		for _, o := range s.topics {
			if o.talk == k.id && !o.private {
				said = append(said, o.text)
			}
		}
		return matches(q, said...)
	}) {
		ks = append(ks, row(k.id, k.kind+" with "+s.person(k.person).first(), clTalk, s.human(k.day), vocab.Face(s.nameOf(k.person), "")))
	}
	slices.Reverse(ks)
	for _, g := range []struct {
		id, label, class, to string
		rows                 []*page.Node
	}{{"people", "People", clPerson, "/people/{id}", ps}, {"tasks", "Promises and tasks", clTask, "/tasks/{id}", ts}, {"talks", "Conversations", clTalk, "/talks/{id}", ks}} {
		if len(g.rows) > 0 {
			b.add(group("found:"+g.id, g.label, "", g.rows...))
			b.Classes[g.class] = halyard.Class{}
			b.act(open("open-"+g.class, "Open", g.to, onClass(g.class)))
		}
	}
	return b
}

func (s views) about(path string) *builder {
	b := newPage(path, "About Keel", vocab.TypeAgendaV1)
	b.add(lead("Keel remembers what you said to each other, and what you promised."),
		quiet("g:never", "What Keel does not do", text("never", "", "It never scores, ranks or compares people. It has no streaks. A late promise of someone else is not shown as an alarm.")),
		quiet("g:private", "Private topics", text("private", "", "Private topics stand on a page of their own. Other pages show only how many there are, and search leaves them out. A colleague may have a legal right to read what you write about them.")),
		quiet("g:sample", "About this mockup", text("sample", "", sampleNote)))
	return b
}
