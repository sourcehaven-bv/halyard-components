package keel

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	halyard "github.com/sourcehaven-bv/halyard/go"

	"github.com/sourcehaven-bv/halyard-components/go/vocab"
)

type refusal struct {
	problem halyard.Problem
	// to is the page that asks for input, with code needs_input.
	to string
}

func refuse(code, path, detail string) *refusal {
	return &refusal{problem: halyard.Problem{Code: code, Path: path, Detail: detail}}
}

func invalid(name, detail string) *refusal {
	return refuse(halyard.CodeInvalid, "/values/"+name, detail)
}

func needsInput(to string) *refusal {
	return &refusal{halyard.Problem{Code: halyard.CodeNeedsInput, Detail: "More input is needed."}, to}
}

// values reads and checks the values of a submit. The first problem wins.
type values struct {
	in   map[string]any
	prob *refusal
}

func (v *values) fail(name, detail string) {
	if v.prob == nil {
		v.prob = invalid(name, detail)
	}
}

func (v *values) raw(name string) string {
	switch x := v.in[name].(type) {
	case nil:
		return ""
	case string:
		return x
	default:
		v.fail(name, "Give one value.")
		return ""
	}
}

// unsafe reports a control character, a line or paragraph separator, or a
// character that changes the reading direction of the text after it.
func unsafe(r rune) bool {
	return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' || r >= '\u202a' && r <= '\u202e' || r >= '\u2066' && r <= '\u2069'
}

// done is the wanted state of a check (vocabulary 5.6). Without a value it
// asks on the page ask.
func (v *values) done(ask string) bool {
	on, given, good := vocab.CheckValue(v.in)
	if v.prob == nil && !given {
		v.prob = needsInput(ask)
	}
	if !good {
		v.fail("done", "Pick one of the choices.")
	}
	return on
}

// line is a value on one line, without unsafe characters.
func (v *values) line(name string, required bool) string {
	s := strings.TrimSpace(v.raw(name))
	switch {
	case required && s == "":
		v.fail(name, "Fill this in.")
	case utf8.RuneCountInString(s) > maxTitle:
		v.fail(name, "Use at most 200 characters.")
	case strings.ContainsFunc(s, unsafe):
		v.fail(name, "Use one line of text.")
	}
	return s
}

func (v *values) text(name string, required bool) string {
	s := strings.TrimSpace(strings.ReplaceAll(v.raw(name), "\r\n", "\n"))
	switch {
	case required && s == "":
		v.fail(name, "Fill this in.")
	case utf8.RuneCountInString(s) > maxText:
		v.fail(name, "This text is too long.")
	case strings.ContainsFunc(s, func(r rune) bool { return unsafe(r) && r != '\n' && r != '\t' }):
		v.fail(name, "The text has characters that cannot be stored.")
	}
	return s
}

func (v *values) choice(name string, allowed []string, required bool) string {
	s := v.raw(name)
	if s == "" && !required {
		return ""
	}
	if !slices.Contains(allowed, s) {
		v.fail(name, "Pick one of the choices.")
	}
	return s
}

// date is a calendar date within ten years of today.
func (v *values) date(s *store, name string, required bool) string {
	d := v.raw(name)
	if d == "" && !required {
		return ""
	}
	if _, ok := parseDay(d); !ok || d < addDays(s.today(), -maxDays) || d > addDays(s.today(), maxDays) {
		v.fail(name, "Give a date within ten years of today.")
		return ""
	}
	return d
}

func (v *values) clock(name string) string {
	s := strings.TrimSpace(v.raw(name))
	if s == "" {
		return ""
	}
	if _, err := time.Parse("15:04", s); err != nil || len(s) != 5 {
		v.fail(name, "Give a time such as 14:00.")
	}
	return s
}

// ref is the id of a stored thing, or "".
func (v *values) ref(s *store, name, prefix string, required bool) string {
	id := v.raw(name)
	if id == "" && !required {
		return ""
	}
	if !strings.HasPrefix(id, prefix) || s.nameOf(id) == "" {
		v.fail(name, "Pick one of the choices.")
	}
	return id
}

// channel is a value a contact block can open (vocabulary 11.14).
func (v *values) channel(name, kind, detail string) string {
	s := v.line(name, false)
	if s != "" && vocab.ChannelLinks(vocab.Channel{Kind: kind, Value: s}) == nil {
		v.fail(name, detail)
	}
	return s
}

const (
	badPhone = "Give 5 to 15 digits, with spaces, dashes or brackets if you like."
	badEmail = "Give an address such as name@example.org."
	badWeb   = "Give an address that starts with https:// or http://."
)
