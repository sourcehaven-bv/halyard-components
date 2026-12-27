package keel

import (
	"strings"

	halyard "github.com/sourcehaven-bv/halyard/go"
	"github.com/sourcehaven-bv/halyard/go/domain/baseline"
	"github.com/sourcehaven-bv/halyard/go/domain/page"

	"github.com/sourcehaven-bv/halyard-components/go/vocab"
)

// record is a row that keeps its identity across pages (core 4.5).
func record(id, label, class string, v map[string]string, r vocab.RecordV1, decor ...halyard.Decoration) *page.Node {
	return block(halyard.Block{ID: id, Type: vocab.TypeRecordV1, Label: label, Class: class, V: tokens(v), Match: id, Decor: decor, Props: r.Encode()})
}

// taskRow is a promise. It names the person unless who is false, as on the
// person's own page.
func (s views) taskRow(t *task, who bool) *page.Node {
	r := vocab.RecordV1{}
	name := ""
	if who {
		name = s.nameOf(t.person)
	}
	r.Fields = []baseline.Field{field("person", "", name), dateField("due", "", s.dueText(t), t.due), field("status", "", ""), field("whose", "", "")}
	if who && t.whose == theirs {
		r.Fields[0].Label = "Waiting for"
	}
	r.Fields = shown(r.Fields...)
	r.Fields = append(r.Fields, field("status", "Status", t.status))
	var decor []halyard.Decoration
	if s.overdue(t) {
		decor = looks(vocab.ToneLook("due", vocab.ToneDanger))
	}
	return record(t.id, t.title, clTask, t.fields(), r, decor...)
}

// dayRow is a promise in the list of a day: a time takes its place in the
// day, and the check carries the status.
func (s views) dayRow(t *task) *page.Node {
	n := s.taskRow(t, true)
	r := vocab.RecordV1{Fields: shown(field("person", "", s.nameOf(t.person)))}
	if t.whose == theirs {
		r.Fields = []baseline.Field{field("person", "Waiting for", s.nameOf(t.person))}
	}
	if s.overdue(t) {
		r.Fields = append(r.Fields, dateField("due", "Due", strings.TrimPrefix(s.said(t.due), "on "), t.due))
	}
	r.Fields = append(r.Fields, field("status", "Status", t.status))
	if t.time != "" && t.due == s.today() {
		sp := s.span(t.due, t.time, 15)
		r.Span = &sp
	}
	n.Block.Props = r.Encode()
	return n
}

func (s views) dueText(t *task) string { return strings.TrimSpace(s.human(t.due) + " " + t.time) }

// taskActions lets rows open and be ticked off.
func (b *builder) taskActions() {
	b.act(open("open-task", "Open", "/tasks/{id}", onClass(clTask)), check("done", "Mark as done", clTask, "status", done),
		ask("edit-task", "Edit", "/tasks/{id}/edit", onClass(clTask)))
	b.Classes[clTask] = halyard.Class{Actions: []string{"done"}}
}

// check is the box that ticks a row (vocabulary 5.6).
func check(id, label, class, fld, on string) halyard.Action {
	a := submit(id, label, onClass(class), fld)
	a.Props = halyard.Props{"check": vocab.Check{Field: fld, On: on}.Encode()}
	return a
}

// topicRow is a topic. tick adds the state that its box shows.
func (s views) topicRow(p *person, t *topic, tick bool) *page.Node {
	by := ""
	if t.by == fromThe {
		by = "From " + p.first()
	}
	fs := shown(field("by", "", by))
	if tick {
		fs = append(fs, field("state", "State", t.state()))
	}
	return record(t.id, t.text, clTopic, t.fields(), vocab.RecordV1{Fields: fs})
}

func (b *builder) topicActions(tick bool) {
	b.act(submit("drop-topic", "Remove", onClass(clTopic), "text"))
	b.Classes[clTopic] = halyard.Class{Actions: []string{"drop-topic"}}
	if tick {
		b.act(check("discussed", "Mark as discussed", clTopic, "state", talked))
		b.Classes[clTopic] = halyard.Class{Actions: []string{"drop-topic", "discussed"}}
	}
}

// talkRow is a conversation led by the face of the person.
func (s views) talkRow(t *talk, label string, fs ...baseline.Field) *page.Node {
	r := vocab.RecordV1{Fields: shown(fs...)}
	if t.day == s.today() && t.time != "" && !t.closed {
		sp := s.span(t.day, t.time, t.minutes)
		r.Span = &sp
	}
	return record(t.id, label, clTalk, t.fields(), r, vocab.Face(s.nameOf(t.person), ""))
}

func (b *builder) talkActions() {
	b.act(open("open-talk", "Open", "/talks/{id}", onClass(clTalk)))
	b.Classes[clTalk] = halyard.Class{}
}

func (s views) personRow(p *person, class string, fs ...baseline.Field) *page.Node {
	return record(p.id, p.name, class, p.fields(), vocab.RecordV1{Fields: shown(fs...)}, vocab.Face(p.name, ""))
}

func (b *builder) personActions() {
	b.act(open("open-person", "Open", "/people/{id}", onClass(clPerson)))
	b.Classes[clPerson] = halyard.Class{}
}

// firstSentence is the start of a longer text, for a row.
func firstSentence(text string) string {
	if i := strings.IndexAny(text, ".\n"); i >= 0 {
		return text[:i+1]
	}
	return text
}
