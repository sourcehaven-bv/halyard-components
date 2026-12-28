package keel

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	halyard "github.com/sourcehaven-bv/halyard/go"

	"github.com/sourcehaven-bv/halyard-components/go/vocab"
)

func ok(o halyard.Outcome) (*halyard.Outcome, *refusal) {
	o.Outcome = halyard.Stored
	return &o, nil
}

func gone() *refusal { return refuse(halyard.CodeNotFound, "", "It is gone.") }

// changes applies the submits to the store.
type changes struct{ *store }

func (s changes) full() *refusal {
	if len(s.people)+len(s.tasks)+len(s.topics)+len(s.talks) >= maxThings {
		return refuse(halyard.CodeConflict, "", "The mockup is full. Restart it to begin again.")
	}
	return nil
}

func (s changes) setDone(t *task, on bool) {
	if on == !t.open() {
		return
	}
	t.status = todo
	if on {
		t.status, t.doneAt = done, s.now()
	}
}

// apply runs action a, which server.Check has allowed, on the thing the
// submit is about.
func (s changes) apply(p *halyard.Page, a *halyard.Action, sub *halyard.Submit) (*halyard.Outcome, *refusal) {
	v := &values{in: sub.Values}
	id := p.Subject
	if a.Scope.Level != halyard.LevelPage && a.Form == "" {
		id = strings.TrimSuffix(sub.Subject, ":notes")
	}
	if strings.HasPrefix(a.ID, "add") || strings.HasPrefix(a.ID, "save-") && id == "" {
		if r := s.full(); r != nil {
			return nil, r
		}
	}
	switch a.ID {
	case "add":
		return s.quickAdd(v)
	case "add-topic":
		return s.addTopic(id, false, v)
	case "add-private-topic":
		return s.addTopic(id, true, v)
	case "add-promise":
		return s.addPromise(s.talk(id), v)
	case "save-task":
		return s.saveTask(s.task(id), v)
	case "save-person":
		return s.savePerson(s.person(id), v)
	case "save-talk":
		return s.saveTalk(s.talk(id), v)
	case "delete":
		return s.remove(id)
	}
	switch {
	case s.task(id) != nil:
		return s.applyTask(s.task(id), a, v, sub)
	case s.topic(id) != nil:
		return s.applyTopic(s.topic(id), a, v, p)
	case s.talk(id) != nil:
		return s.applyTalk(s.talk(id), a, v)
	case s.person(id) != nil && a.ID == "not-now":
		x := s.person(id)
		x.notNow = addDays(s.today(), max(x.every, 7))
		return ok(halyard.Outcome{Notice: "Keel names " + x.first() + " again " + s.said(x.notNow) + "."})
	}
	return nil, gone()
}

// quickAdd stores a line, or asks which person it means.
func (s changes) quickAdd(v *values) (*halyard.Outcome, *refusal) {
	in := v.line("title", true)
	if v.prob != nil {
		return nil, v.prob
	}
	r := s.read(in)
	if r.title == "" {
		v.fail("title", "Say what it is, not only when.")
		return nil, v.prob
	}
	if len(r.people) > 1 {
		return nil, needsInput(r.formPath())
	}
	t := &task{id: s.id("t"), title: r.title, status: todo, whose: r.whose, due: r.due, time: r.time}
	if len(r.people) == 1 {
		t.person = r.people[0].id
	}
	s.tasks = append(s.tasks, t)
	return ok(halyard.Outcome{Focus: t.id, Notice: s.stored(t)})
}

func (s changes) addTopic(id string, private bool, v *values) (*halyard.Outcome, *refusal) {
	person := id
	if k := s.talk(id); k != nil {
		person = k.person
	}
	if s.person(person) == nil {
		return nil, gone()
	}
	text := v.line("text", true)
	if v.prob != nil {
		return nil, v.prob
	}
	s.topics = append(s.topics, &topic{id: s.id("o"), person: person, text: text, by: fromMe, private: private})
	return ok(halyard.Outcome{})
}

func (s changes) addPromise(k *talk, v *values) (*halyard.Outcome, *refusal) {
	if k == nil {
		return nil, gone()
	}
	in, whose := v.line("title", true), v.choice("whose", []string{mine, theirs}, true)
	if v.prob != nil {
		return nil, v.prob
	}
	// The day and time in the line count; the person is the one in the conversation.
	r := s.read(in)
	if r.title == "" {
		v.fail("title", "Say what it is, not only when.")
		return nil, v.prob
	}
	s.tasks = append(s.tasks, &task{id: s.id("t"), title: r.title, status: todo, whose: whose, person: k.person, talk: k.id, due: r.due, time: r.time})
	return ok(halyard.Outcome{})
}

func (s changes) applyTask(t *task, a *halyard.Action, v *values, sub *halyard.Submit) (*halyard.Outcome, *refusal) {
	switch a.ID {
	case "done":
		on := v.done("/tasks/" + t.id + "/done")
		if v.prob != nil {
			return nil, v.prob
		}
		s.setDone(t, on)
	case "due":
		if _, given := v.in["value"]; !given && a.Form == "" {
			return nil, needsInput("/tasks/" + t.id + "/edit/due")
		}
		d := v.date(s.store, "value", false)
		if v.prob != nil {
			return nil, v.prob
		}
		if t.due = d; d == "" {
			t.time = ""
		}
	case "move-task":
		d, c := s.moved(v)
		if v.prob != nil {
			return nil, v.prob
		}
		t.due, t.time = d, c
	case "tick":
		i, on, item, good := vocab.TickValues(v.in)
		if !good {
			return nil, needsInput("/tasks/" + t.id + "/edit")
		}
		all := vocab.Tasks(t.notes)
		if i >= len(all) || all[i].Text != item {
			return nil, refuse(halyard.CodeStale, "/fields/notes", "The notes changed. Look again and retry.")
		}
		notes, good := vocab.TickTask(t.notes, i, on)
		if !good {
			return nil, invalid("task", "No such item.")
		}
		t.notes = notes
	default:
		return nil, gone()
	}
	return ok(halyard.Outcome{Dismiss: a.Form != ""})
}

func (s changes) applyTopic(t *topic, a *halyard.Action, v *values, p *halyard.Page) (*halyard.Outcome, *refusal) {
	switch a.ID {
	case "discussed":
		// The page is that of a conversation, or the question for one.
		k := s.talk(p.Subject)
		if u, err := url.Parse(p.Path); err == nil && k == nil {
			k = s.talk(u.Query().Get("talk"))
		}
		ask := "/topics/" + t.id + "/done"
		if k != nil {
			ask += "?talk=" + k.id
		}
		on := v.done(ask)
		if v.prob != nil {
			return nil, v.prob
		}
		t.talk = ""
		if on {
			if k == nil {
				k = s.openTalk(s.person(t.person))
			}
			if k == nil || k.person != t.person {
				return nil, gone()
			}
			t.talk = k.id
		}
		return ok(halyard.Outcome{Dismiss: a.Form != ""})
	case "drop-topic":
		s.topics = slices.DeleteFunc(s.topics, func(x *topic) bool { return x == t })
	case "share-topic":
		t.private = false
		return ok(halyard.Outcome{Notice: "This topic now shows on the page of the conversation."})
	default:
		return nil, gone()
	}
	return ok(halyard.Outcome{})
}

func (s changes) applyTalk(k *talk, a *halyard.Action, v *values) (*halyard.Outcome, *refusal) {
	switch a.ID {
	case "notes":
		notes := v.text("notes", false)
		if v.prob != nil {
			return nil, v.prob
		}
		k.notes = notes
		return ok(halyard.Outcome{})
	case "reopen":
		k.closed = false
	case "move-talk":
		d, c := s.moved(v)
		if v.prob != nil {
			return nil, v.prob
		}
		k.day = d
		// A drop on a day in the month view keeps the time of a conversation.
		if c != "" {
			k.time = c
		}
	case "close":
		d, c := v.date(s.store, "next", false), v.clock("time")
		if v.prob == nil && d != "" && d <= k.day {
			v.fail("next", "Pick a day after this conversation.")
		}
		if v.prob != nil {
			return nil, v.prob
		}
		p := s.person(k.person)
		k.closed = true
		notice := s.carry(p)
		if d != "" {
			if r := s.full(); r != nil {
				k.closed = false
				return nil, r
			}
			s.talks = append(s.talks, &talk{id: s.id("k"), person: p.id, kind: k.kind, day: d, time: c, minutes: k.minutes})
			notice = strings.Replace(notice, "to the next time", "to "+strings.TrimPrefix(s.said(d), "on "), 1)
		}
		return ok(halyard.Outcome{Dismiss: true, Notice: notice})
	default:
		return nil, gone()
	}
	return ok(halyard.Outcome{})
}

// moved reads the start of a dragged span as a day and a time.
func (s changes) moved(v *values) (string, string) {
	start, clock := v.raw("start"), ""
	if _, isDay := parseDay(start); !isDay {
		at, err := time.Parse(time.RFC3339, start)
		if err != nil {
			v.fail("start", "Give a date or a time.")
			return "", ""
		}
		at = at.In(s.now().Location())
		start, clock = day(at), at.Format("15:04")
	}
	v.in = map[string]any{"start": start}
	return v.date(s.store, "start", true), clock
}

func (s changes) saveTask(old *task, v *values) (*halyard.Outcome, *refusal) {
	n := task{status: todo}
	if old != nil {
		n = *old
	}
	n.title, n.whose = v.line("title", true), v.choice("whose", []string{mine, theirs}, true)
	n.person, n.due, n.time, n.notes = v.ref(s.store, "person", "p", false), v.date(s.store, "due", false), v.clock("time"), v.text("notes", false)
	if n.time != "" && n.due == "" {
		v.fail("due", "A time needs a day.")
	}
	if v.prob != nil {
		return nil, v.prob
	}
	if old != nil {
		if n.person != old.person {
			// It was agreed with somebody else.
			n.talk = ""
		}
		*old = n
		return ok(halyard.Outcome{Dismiss: true})
	}
	n.id = s.id("t")
	s.tasks = append(s.tasks, &n)
	return ok(halyard.Outcome{Dismiss: true, Focus: n.id, Notice: s.stored(&n)})
}

func (s changes) savePerson(old *person, v *values) (*halyard.Outcome, *refusal) {
	n := person{}
	if old != nil {
		n = *old
	}
	n.name, n.role, n.circle = v.line("name", true), v.line("role", false), v.choice("circle", circles, true)
	n.mobile, n.phone, n.email = v.channel("mobile", "mobile", badPhone), v.channel("phone", "phone", badPhone), v.channel("email", "email", badEmail)
	n.address, n.goal, n.goalNext = v.line("address", false), v.line("goal", false), v.line("goalNext", false)
	i := slices.IndexFunc(rhythms, func(r rhythm) bool { return r.label == v.raw("every") })
	if i < 0 {
		v.fail("every", "Pick one of the choices.")
	} else {
		n.every = rhythms[i].days
	}
	n.birthday = ""
	if b := v.raw("birthday"); b != "" {
		if _, good := parseDay(b); !good {
			v.fail("birthday", "Give a date.")
		} else {
			n.birthday = b[5:]
		}
	}
	if v.prob != nil {
		return nil, v.prob
	}
	if old != nil {
		*old = n
		return ok(halyard.Outcome{Dismiss: true})
	}
	n.id = s.id("p")
	s.people = append(s.people, &n)
	return ok(halyard.Outcome{Dismiss: true, Focus: n.id, Notice: n.first() + " is added."})
}

func (s changes) saveTalk(old *talk, v *values) (*halyard.Outcome, *refusal) {
	n := talk{}
	if old != nil {
		n = *old
	} else {
		n.person = v.ref(s.store, "person", "p", true)
	}
	n.kind, n.day, n.time = v.choice("kind", kinds, true), v.date(s.store, "day", true), v.clock("time")
	n.minutes, _ = strconv.Atoi(v.choice("minutes", durations, true))
	if v.prob != nil {
		return nil, v.prob
	}
	if old != nil {
		*old = n
		return ok(halyard.Outcome{Dismiss: true})
	}
	n.id = s.id("k")
	s.talks = append(s.talks, &n)
	return ok(halyard.Outcome{Dismiss: true, Notice: "Planned with " + s.person(n.person).first() + ", " + strings.TrimPrefix(s.said(n.day), "on ") + at(n.time) + "."})
}

// remove deletes a thing. With a person go all conversations, topics and
// promises.
func (s changes) remove(id string) (*halyard.Outcome, *refusal) {
	var to string
	switch {
	case s.task(id) != nil:
		to = "/tasks"
		s.tasks = slices.DeleteFunc(s.tasks, func(t *task) bool { return t.id == id })
	case s.talk(id) != nil:
		to = "/people/" + s.talk(id).person
		s.talks = slices.DeleteFunc(s.talks, func(t *talk) bool { return t.id == id })
		s.topics = slices.DeleteFunc(s.topics, func(t *topic) bool { return t.talk == id })
		for _, t := range s.tasks {
			if t.talk == id {
				t.talk = ""
			}
		}
	case s.person(id) != nil:
		to = "/people"
		s.people = slices.DeleteFunc(s.people, func(p *person) bool { return p.id == id })
		s.talks = slices.DeleteFunc(s.talks, func(t *talk) bool { return t.person == id })
		s.topics = slices.DeleteFunc(s.topics, func(t *topic) bool { return t.person == id })
		s.tasks = slices.DeleteFunc(s.tasks, func(t *task) bool { return t.person == id })
	default:
		return nil, gone()
	}
	return ok(halyard.Outcome{To: to, Notice: "Deleted."})
}
