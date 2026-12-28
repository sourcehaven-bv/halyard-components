package keel

import (
	"cmp"
	"fmt"
	"hash/fnv"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Limits on what a client can store.
const (
	maxTitle  = 200
	maxText   = 10000
	maxThings = 2000
	maxDays   = 3660
	// maxPath bounds a path with its query: a form with the longest title fits.
	maxPath = 8 << 10
	// maxMoments is the most moments a client draws (vocabulary 13).
	maxMoments = 60
)

const (
	todo, done      = "To do", "Done"
	open_, talked   = "To discuss", "Discussed"
	mine, theirs    = "I promised", "They promised"
	fromMe, fromThe = "Me", "Them"
	reports         = "Direct reports"
)

// The fixed value lists. Each value is also its own label.
var (
	circles   = []string{reports, "Work", "Family", "Friends"}
	kinds     = []string{"One-to-one", "Call", "Coffee", "Dinner", "Review"}
	durations = []string{"15", "30", "45", "60", "90", "120"}
)

// rhythm is how often the user wants to speak someone.
type rhythm struct {
	days  int
	label string
}

var rhythms = []rhythm{{0, "No rhythm"}, {7, "Every week"}, {14, "Every two weeks"}, {30, "Every month"}, {90, "Every three months"}}

func rhythmLabel(days int) string {
	for _, r := range rhythms {
		if r.days == days {
			return r.label
		}
	}
	return rhythms[0].label
}

type person struct {
	id, name, role, circle        string
	mobile, phone, email, address string
	birthday                      string // MM-DD, or ""
	every                         int    // days, or 0
	notNow                        string // the day until which the user skipped the rhythm
	goal, goalNext                string
}

// first is the name people use.
func (p *person) first() string { f, _, _ := strings.Cut(p.name, " "); return f }

// task is a promise with a direction, or a thing to do without a person.
type task struct {
	id, title, status string
	whose             string // mine or theirs
	person, talk      string // ids, or ""
	due, time         string // YYYY-MM-DD and HH:MM, or ""
	notes             string
	doneAt            time.Time
}

// topic is something to discuss. It stays with the person until it was
// discussed in a conversation.
type topic struct {
	id, person, text, by string
	private              bool
	talk                 string // the conversation it was discussed in, or ""
}

type talk struct {
	id, person, kind string
	day, time        string
	minutes          int
	notes            string
	closed           bool
}

type store struct {
	now    func() time.Time
	next   int
	people []*person
	tasks  []*task
	topics []*topic
	talks  []*talk
}

func (s *store) id(prefix string) string {
	s.next++
	return prefix + strconv.Itoa(s.next)
}

func find[T any](list []*T, keep func(*T) bool) *T {
	if i := slices.IndexFunc(list, keep); i >= 0 {
		return list[i]
	}
	return nil
}

func filter[T any](list []*T, keep func(*T) bool) []*T {
	var out []*T
	for _, x := range list {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

func (s *store) person(id string) *person {
	return find(s.people, func(p *person) bool { return p.id == id })
}
func (s *store) task(id string) *task { return find(s.tasks, func(t *task) bool { return t.id == id }) }
func (s *store) topic(id string) *topic {
	return find(s.topics, func(t *topic) bool { return t.id == id })
}
func (s *store) talk(id string) *talk { return find(s.talks, func(t *talk) bool { return t.id == id }) }

// nameOf is the name of the person with this id, or "".
func (s *store) nameOf(id string) string {
	if p := s.person(id); p != nil {
		return p.name
	}
	return ""
}

func (s *store) today() string { return day(s.now()) }

func day(t time.Time) string { return t.Format(time.DateOnly) }

func parseDay(v string) (time.Time, bool) {
	t, err := time.Parse(time.DateOnly, v)
	return t, err == nil
}

// addDays returns the date n days after d.
func addDays(d string, n int) string {
	t, ok := parseDay(d)
	if !ok {
		return d
	}
	return day(t.AddDate(0, 0, n))
}

// daysTo is the number of days from today to d.
func (s *store) daysTo(d string) int {
	a, _ := parseDay(s.today())
	b, _ := parseDay(d)
	return int(b.Sub(a).Hours() / 24)
}

// human is a date as people say it in a list: "Tomorrow", "Friday", "24 Nov".
func (s *store) human(d string) string {
	t, ok := parseDay(d)
	if !ok {
		return ""
	}
	switch n := s.daysTo(d); {
	case n == 0:
		return "Today"
	case n == 1:
		return "Tomorrow"
	case n == -1:
		return "Yesterday"
	case n > 1 && n < 7:
		return t.Format("Monday")
	case t.Year() != s.now().Year():
		return t.Format("2 Jan 2006")
	}
	return t.Format("Mon 2 Jan")
}

// said is a date inside a sentence: "today", "on Friday", "on 24 November".
func (s *store) said(d string) string {
	t, ok := parseDay(d)
	if !ok {
		return ""
	}
	switch n := s.daysTo(d); {
	case n >= -1 && n <= 1:
		return strings.ToLower(s.human(d))
	case n > 1 && n < 7:
		return "on " + t.Format("Monday")
	case n < -1 && n > -7:
		return "last " + t.Format("Monday")
	}
	return "on " + t.Format("Monday 2 January")
}

var numbers = []string{"no", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve"}

// count is a number of things in words: "one promise", "three promises".
func count(n int, one, many string) string {
	w := strconv.Itoa(n)
	if n < len(numbers) {
		w = numbers[n]
	}
	if n == 1 {
		return w + " " + one
	}
	return w + " " + many
}

// join lists parts as in a sentence.
func join(parts ...string) string {
	parts = slices.DeleteFunc(slices.Clone(parts), func(p string) bool { return p == "" })
	if len(parts) < 2 {
		return strings.Join(parts, "")
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}

func upper(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func (t *task) open() bool { return t.status != done }

// overdue is only for the user's own promises: a late promise of someone
// else is a fact, not an alarm (spec section 2).
func (s *store) overdue(t *task) bool {
	return t.open() && t.whose == mine && t.due != "" && t.due < s.today()
}

// when sorts by day and time; a day without a time comes after the timed
// ones, and nothing without a day comes first.
func when(d, clock string) string {
	return cmp.Or(d, "9999") + " " + cmp.Or(clock, "24:00")
}

func (s *store) tasksBy(keep func(*task) bool) []*task {
	out := filter(s.tasks, keep)
	slices.SortStableFunc(out, func(a, b *task) int { return cmp.Compare(when(a.due, a.time), when(b.due, b.time)) })
	return out
}

// talksBy returns conversations, the first one first.
func (s *store) talksBy(keep func(*talk) bool) []*talk {
	out := filter(s.talks, keep)
	slices.SortStableFunc(out, func(a, b *talk) int { return cmp.Compare(when(a.day, a.time), when(b.day, b.time)) })
	return out
}

func (s *store) firstTalk(keep func(*talk) bool) *talk {
	if out := s.talksBy(keep); len(out) > 0 {
		return out[0]
	}
	return nil
}

// nextTalk is the first planned conversation with p, today or later, or nil.
func (s *store) nextTalk(p *person) *talk {
	return s.firstTalk(func(t *talk) bool { return t.person == p.id && !t.closed && t.day >= s.today() })
}

// unclosed is the first conversation with p from before today that nobody
// closed, or nil.
func (s *store) unclosed(p *person) *talk {
	return s.firstTalk(func(t *talk) bool { return t.person == p.id && s.late(t) })
}

// late reports whether t was before today and nobody closed it.
func (s *store) late(t *talk) bool { return !t.closed && t.day < s.today() }

// openTalk is the conversation in which a topic with p is discussed: the
// first one that is not closed, or nil.
func (s *store) openTalk(p *person) *talk {
	return cmp.Or(s.unclosed(p), s.nextTalk(p))
}

// fresh reports whether t is open or was done today, so the box that
// ticked it off can undo it.
func (s *store) fresh(t *task) bool {
	return t.open() || day(t.doneAt.In(s.now().Location())) == s.today()
}

// pastTalks are the closed conversations with p, the newest first.
func (s *store) pastTalks(p *person) []*talk {
	out := s.talksBy(func(t *talk) bool { return t.person == p.id && t.closed })
	slices.Reverse(out)
	return out
}

// expected is the day the rhythm of p asks for, or "".
func (s *store) expected(p *person) string {
	if p.every == 0 {
		return ""
	}
	d := s.today()
	if past := s.pastTalks(p); len(past) > 0 {
		d = addDays(past[0].day, p.every)
	}
	return max(d, p.notNow)
}

// soon reports whether the rhythm of p asks for a conversation within
// three days, none is planned and none waits to be closed.
func (s *store) soon(p *person) bool {
	e := s.expected(p)
	return e != "" && s.openTalk(p) == nil && s.daysTo(e) <= 3
}

// openTopics are the topics with p that were not discussed.
func (s *store) openTopics(p *person, private bool) []*topic {
	return filter(s.topics, func(t *topic) bool { return t.person == p.id && t.talk == "" && t.private == private })
}

func (s *store) promises(p *person, whose string) []*task {
	return s.tasksBy(func(t *task) bool { return t.person == p.id && t.whose == whose && t.open() })
}

// rhythmText says the rhythm in words.
func (s *store) rhythmText(p *person) string {
	var out []string
	if p.every > 0 {
		out = append(out, "About "+strings.ToLower(rhythmLabel(p.every))+".")
	}
	if past := s.pastTalks(p); len(past) > 0 {
		out = append(out, "You last spoke "+s.said(past[0].day)+".")
	} else {
		out = append(out, "You have not written about a conversation yet.")
	}
	late := s.unclosed(p)
	if late != nil {
		out = append(out, "The conversation of "+strings.TrimPrefix(s.said(late.day), "on ")+" is not closed yet.")
	}
	if n := s.nextTalk(p); n != nil {
		out = append(out, "The next time is "+strings.TrimPrefix(s.said(n.day), "on ")+at(n.time)+".")
	} else if e := s.expected(p); e != "" && s.daysTo(e) > 0 {
		out = append(out, "A next time could be "+strings.TrimPrefix(s.said(e), "on ")+".")
	} else if e != "" && late == nil {
		out = append(out, "This is a good time to plan the next one.")
	}
	return strings.Join(out, " ")
}

func at(clock string) string {
	if clock == "" {
		return ""
	}
	return " at " + clock
}

// birthdayNext is the next birthday of p as a date, or "".
func (s *store) birthdayNext(p *person) string {
	for y := s.now().Year(); p.birthday != "" && y < s.now().Year()+9; y++ {
		if d := fmt.Sprintf("%d-%s", y, p.birthday); d >= s.today() {
			if _, ok := parseDay(d); ok {
				return d
			}
		}
	}
	return ""
}

// token is the version token of a field value (core 7.3). Equal values
// have equal tokens, so a change that was undone is not stale.
func token(v string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(v))
	return fmt.Sprintf("v%012x", h.Sum64()&0xffffffffffff)
}

func tokens(fields map[string]string) map[string]string {
	out := make(map[string]string, len(fields))
	for k, v := range fields {
		out[k] = token(v)
	}
	return out
}

func (t *task) fields() map[string]string {
	return map[string]string{"title": t.title, "status": t.status, "whose": t.whose, "person": t.person, "due": t.due,
		"time": t.time, "notes": t.notes,
		// A drag in the calendar changes both ends of the span.
		"start": t.due + t.time, "end": t.due + t.time}
}

func (t *talk) fields() map[string]string {
	return map[string]string{"person": t.person, "kind": t.kind, "day": t.day, "time": t.time, "minutes": strconv.Itoa(t.minutes),
		"notes": t.notes, "closed": strconv.FormatBool(t.closed), "start": t.day + t.time, "end": t.day + t.time + strconv.Itoa(t.minutes)}
}

func (p *person) fields() map[string]string {
	return map[string]string{"name": p.name, "role": p.role, "circle": p.circle, "mobile": p.mobile, "phone": p.phone, "email": p.email,
		"address": p.address, "birthday": p.birthday, "every": strconv.Itoa(p.every), "goal": p.goal, "goalNext": p.goalNext, "notNow": p.notNow}
}

func (t *topic) state() string {
	if t.talk != "" {
		return talked
	}
	return open_
}

func (t *topic) fields() map[string]string {
	return map[string]string{"text": t.text, "state": t.state(), "private": strconv.FormatBool(t.private), "by": t.by}
}

// carry says what stays open after a conversation.
func (s *store) carry(p *person) string {
	topics, promises := len(s.openTopics(p, false)), len(s.promises(p, mine))+len(s.promises(p, theirs))
	var parts []string
	if topics > 0 {
		parts = append(parts, count(topics, "topic", "topics"))
	}
	if promises > 0 {
		parts = append(parts, count(promises, "promise", "promises"))
	}
	if len(parts) == 0 {
		return "Everything is discussed and every promise is kept."
	}
	verb := " carry over"
	if topics+promises == 1 {
		verb = " carries over"
	}
	return upper(join(parts...)) + verb + " to the next time."
}
