package keel

import (
	"net/url"
	"slices"
	"strconv"

	"github.com/sourcehaven-bv/halyard/go/domain/baseline"
	"github.com/sourcehaven-bv/halyard/go/domain/page"
)

// taskPage is a page with one form, opened as a task (core 6.5).
func taskPage(path, title, subject string, f *page.Node, act, label string, touches ...string) *builder {
	b := newPage(path, title, "")
	b.Subject = subject
	b.add(f)
	b.act(formSubmit(act, label, f.Markup.ID, touches...))
	return b
}

func pick(name, label, value string, values []string, required bool) *page.Node {
	return input(label, baseline.InputV1{Name: name, Input: "choice", Value: value, Required: required, Choices: choices(values)})
}

func line(name, label, value string, required bool, help string) *page.Node {
	return input(label, baseline.InputV1{Name: name, Value: value, Required: required, Help: help, MaxLength: maxTitle})
}

func clock(value string) *page.Node {
	return input("Time", baseline.InputV1{Name: "time", Value: value, Pattern: "[0-2][0-9]:[0-5][0-9]", Placeholder: "14:00"})
}

// who asks for a person. only limits the choices to these ids.
func (s views) who(value string, required bool, only []string) *page.Node {
	var cs []baseline.Choice
	for _, p := range s.people {
		if len(only) == 0 || slices.Contains(only, p.id) {
			label := p.name
			if len(only) > 0 {
				label += ", " + p.role
			}
			cs = append(cs, baseline.Choice{Value: p.id, Label: label})
		}
	}
	return input("Person", baseline.InputV1{Name: "person", Input: "choice", Value: value, Required: required, Choices: cs})
}

func (s views) taskForm(path string, t *task, u *url.URL) *builder {
	if t != nil {
		f := form("form:task", "Edit task", tokens(t.fields()), line("title", "What", t.title, true, ""),
			input("Whose", baseline.InputV1{Name: "whose", Input: "choice", Value: t.whose, Required: true, Choices: whoseChoices(s.person(t.person))}),
			s.who(t.person, false, nil), input("Due", baseline.InputV1{Name: "due", Input: "date", Value: t.due}), clock(t.time),
			input("Notes", baseline.InputV1{Name: "notes", Input: "longtext", Value: t.notes, MaxLength: maxText, Help: "A line that starts with - [ ] becomes a box to tick."}))
		return taskPage(path, "Edit task", t.id, f, "save-task", "Save", "title", "whose", "person", "due", "time", "notes")
	}
	q := u.Query()
	only := slices.DeleteFunc(slices.Clone(q["among"]), func(id string) bool { return s.person(id) == nil })
	whose := mine
	if q.Get("whose") == theirs {
		whose = theirs
	}
	due := q.Get("due")
	if _, ok := parseDay(due); !ok {
		due = ""
	}
	who := s.who(s.known(q.Get("person")), len(only) > 1, only)
	f := form("form:task", "New task", nil, line("title", "What", clip(q.Get("title")), true, ""), who,
		input("Whose", baseline.InputV1{Name: "whose", Input: "choice", Value: whose, Required: true, Choices: whoseChoices(s.person(q.Get("person")))}),
		input("Due", baseline.InputV1{Name: "due", Input: "date", Value: due}), clock(clip(q.Get("time"))),
		input("Notes", baseline.InputV1{Name: "notes", Input: "longtext", MaxLength: maxText}))
	title := "New task"
	if len(only) > 1 {
		title = "Which " + s.person(only[0]).first() + "?"
	}
	return taskPage(path, title, "", f, "save-task", "Add")
}

func (s views) known(id string) string {
	if s.person(id) == nil {
		return ""
	}
	return id
}

// clip bounds a value from the query, which anybody can write.
func clip(v string) string {
	if r := []rune(v); len(r) > maxTitle {
		return string(r[:maxTitle])
	}
	return v
}

func (s views) taskAsk(path string, t *task, rest string) *builder {
	switch rest {
	case "edit/due":
		return taskPage(path, t.title, t.id, form("form:ask", "Due date", tokens(t.fields()),
			input("Due", baseline.InputV1{Name: "value", Input: "date", Value: t.due})), "due", "Save", "due")
	case "done":
		return taskPage(path, t.title, t.id, form("form:ask", "Done", tokens(t.fields()),
			input("Done", baseline.InputV1{Name: "done", Input: "boolean", Value: strconv.FormatBool(!t.open())})), "done", "Save", "status")
	}
	return nil
}

// topicAsk asks whether a topic was discussed. It does not show the text of
// a private topic (spec section 7).
func topicAsk(path string, t *topic) *builder {
	title := t.text
	if t.private {
		title = "Private topic"
	}
	return taskPage(path, title, t.id, form("form:ask", "Discussed", tokens(t.fields()),
		input("Discussed", baseline.InputV1{Name: "done", Input: "boolean", Value: strconv.FormatBool(t.talk != "")})), "discussed", "Save", "state")
}

func (s views) personForm(path string, p *person) *builder {
	title, label, id := "Edit", "Save", ""
	var v map[string]string
	var touches []string
	if p == nil {
		p = &person{circle: circles[0], every: 14}
		title, label = "Add a person", "Add"
	} else {
		id, v = p.id, tokens(p.fields())
		touches = []string{"name", "role", "circle", "mobile", "phone", "email", "address", "birthday", "every", "goal", "goalNext"}
	}
	var often []string
	for _, r := range rhythms {
		often = append(often, r.label)
	}
	born := ""
	if p.birthday != "" {
		born = "2000-" + p.birthday
	}
	f := form("form:person", title, v, line("name", "Name", p.name, true, ""), line("role", "Who they are to you", p.role, false, "Such as designer, sister or neighbour."),
		pick("circle", "Circle", p.circle, circles, true), pick("every", "How often you want to speak", rhythmLabel(p.every), often, true),
		line("mobile", "Mobile", p.mobile, false, ""), line("phone", "Phone", p.phone, false, ""), line("email", "Email", p.email, false, ""),
		line("address", "Address", p.address, false, ""),
		input("Birthday", baseline.InputV1{Name: "birthday", Input: "date", Value: born, Help: "The year is not stored."}),
		line("goal", "Working towards", p.goal, false, "In their own words, as you agreed it."), line("goalNext", "Next step", p.goalNext, false, ""))
	return taskPage(path, title, id, f, "save-person", label, touches...)
}

func (s views) talkForm(path string, t *talk, u *url.URL) *builder {
	if t != nil {
		f := form("form:talk", "Change the time", tokens(t.fields()), pick("kind", "Kind", t.kind, kinds, true),
			input("Day", baseline.InputV1{Name: "day", Input: "date", Value: t.day, Required: true}), clock(t.time),
			pick("minutes", "Minutes", strconv.Itoa(t.minutes), durations, true))
		return taskPage(path, "Change the time", t.id, f, "save-talk", "Save", "kind", "day", "time", "minutes")
	}
	p := s.person(u.Query().Get("person"))
	kind, d, id := kinds[0], s.today(), ""
	if p != nil {
		id = p.id
		d = max(s.expected(p), s.today())
		if p.circle != reports {
			kind = "Call"
		}
	}
	f := form("form:talk", "Plan a conversation", nil, s.who(id, true, nil), pick("kind", "Kind", kind, kinds, true),
		input("Day", baseline.InputV1{Name: "day", Input: "date", Value: d, Required: true}), clock(""), pick("minutes", "Minutes", "30", durations, true))
	return taskPage(path, "Plan a conversation", "", f, "save-talk", "Plan")
}

// closeForm closes a conversation and proposes the next one from the rhythm.
func (s views) closeForm(path string, t *talk) *builder {
	if t.closed {
		return nil
	}
	p := s.person(t.person)
	next, help := "", "Leave this empty to plan it later."
	if other := s.firstTalk(func(x *talk) bool { return x.person == p.id && !x.closed && x.id != t.id && x.day >= s.today() }); other != nil {
		help = "The next one is already planned " + s.said(other.day) + "."
	} else if p.every > 0 {
		next = addDays(max(t.day, s.today()), p.every)
	}
	f := form("form:close", "Close the conversation", tokens(t.fields()),
		input("Next conversation", baseline.InputV1{Name: "next", Input: "date", Value: next, Help: help}), clock(t.time))
	b := taskPage(path, "Close the conversation", t.id, f, "close", "Close", "closed")
	b.root.Children = append([]*page.Node{text("carry", "", s.carry(p))}, b.root.Children...)
	return b
}
