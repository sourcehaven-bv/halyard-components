package keel

import (
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
)

// reading is what quick add understood of a line.
type reading struct {
	title, whose string
	due, time    string
	// people are the persons a name in the line can mean. More than one is
	// a question for the user.
	people []*person
}

var weekdays = map[string]time.Weekday{"monday": 1, "tuesday": 2, "wednesday": 3, "thursday": 4, "friday": 5, "saturday": 6, "sunday": 0}

const waiting = "waiting for "

// read finds a day, a time and a person in a line such as "call Noor friday
// 14:00". The day and the time leave the title, with the "on" or "at"
// before them; the name stays. The last day and time win.
func (s *store) read(line string) reading {
	r := reading{whose: mine}
	if len(line) > len(waiting) && strings.EqualFold(line[:len(waiting)], waiting) {
		r.whose = theirs
	}
	words := strings.Fields(line)
	drop := make([]bool, len(words))
	take := func(i int, preposition string) {
		drop[i] = true
		if i > 0 && strings.EqualFold(words[i-1], preposition) {
			drop[i-1] = true
		}
	}
	for i, w := range words {
		w = strings.ToLower(strings.TrimRight(w, ".,;"))
		switch wd, ok := weekdays[w]; {
		case ok:
			// The next one: today's own name means a week from now.
			n := (int(wd) - int(s.now().Weekday()) + 7) % 7
			if n == 0 {
				n = 7
			}
			r.due = addDays(s.today(), n)
			take(i, "on")
		case w == "today":
			r.due = s.today()
			take(i, "")
		case w == "tomorrow":
			r.due = addDays(s.today(), 1)
			take(i, "")
		case len(w) == 5 && w[2] == ':':
			if _, err := time.Parse("15:04", w); err == nil {
				r.time = w
				take(i, "at")
			}
		}
	}
	if r.time != "" && r.due == "" {
		r.due = s.today()
	}
	var keep []string
	for i, w := range words {
		if !drop[i] {
			keep = append(keep, w)
		}
	}
	r.title = strings.Join(keep, " ")
	r.people = s.named(keep)
	return r
}

// named are the persons whose name is in words: a full name first, else
// everybody with that first name.
func (s *store) named(words []string) []*person {
	clean := make([]string, len(words))
	for i, w := range words {
		w = strings.TrimFunc(w, func(r rune) bool { return !unicode.IsLetter(r) })
		w = strings.TrimSuffix(strings.TrimSuffix(w, "'s"), "’s")
		clean[i] = strings.ToLower(w)
	}
	text := " " + strings.Join(clean, " ") + " "
	if full := filter(s.people, func(p *person) bool { return strings.Contains(text, " "+strings.ToLower(p.name)+" ") }); len(full) > 0 {
		return full
	}
	return filter(s.people, func(p *person) bool { return slices.Contains(clean, strings.ToLower(p.first())) })
}

// formPath opens the task form with a reading filled in. The title is in
// the query, as in every form the app opens.
func (r reading) formPath() string {
	q := url.Values{"title": {r.title}, "whose": {r.whose}}
	if r.due != "" {
		q.Set("due", r.due)
	}
	if r.time != "" {
		q.Set("time", r.time)
	}
	for _, p := range r.people {
		q.Add("among", p.id)
	}
	return "/tasks/new?" + q.Encode()
}

// said tells what was stored.
func (s *store) stored(t *task) string {
	out := "Added"
	if p := s.person(t.person); p != nil {
		out += " for " + p.first()
	}
	if t.due != "" {
		out += ", " + strings.TrimPrefix(s.said(t.due), "on ") + at(t.time)
	}
	return out + "."
}
