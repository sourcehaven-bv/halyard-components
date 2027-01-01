package tuilens

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func TestResponsiveCalendar(t *testing.T) {
	p := fixtureNamed(t, "calendar.json")
	if forms := planningForms(&p); len(forms) != 1 || forms[0].id != "form:period" {
		t.Fatal(forms)
	}
	h := newHarness(t, &p)
	for _, size := range [][2]int{{44, 10}, {76, 18}, {116, 32}} {
		h.v.Select("HOL-1")
		got := ansi.Strip(h.view(size[0], size[1]))
		if !strings.Contains(got, "Office") || !strings.Contains(got, "December 2026") || strings.Contains(got, "form:period") {
			t.Fatalf("%v\n%s", size, got)
		}
		if strings.Contains(got, "│") != (size[0] > 50) {
			t.Fatalf("unexpected layout for %v\n%s", size, got)
		}
	}
	p.Blocks[0].Props["input"] = "file"
	if len(planningForms(&p)) != 0 {
		t.Fatal("file picker must stay in the outline")
	}
}

func TestPlanningSecondQuery(t *testing.T) {
	p := fixtureNamed(t, "calendar.json")
	m := p.Markup[0]
	m.ID, m.Start, m.End, m.Label = "form:date", m.End, m.End, "Date"
	p.Markup[0].End = p.Markup[0].Start
	p.Markup = append(p.Markup, m)
	a := p.Actions[0]
	target := *a.Scope.Target
	target.ID = m.ID
	a.ID, a.Form, a.Scope.Target, a.Label = "date", m.ID, &target, "Date"
	p.Actions = append(p.Actions, a)
	h := newHarness(t, &p)
	if ok, _ := h.v.Key("f2"); !ok || len(h.forms) != 1 || h.forms[0] != m.ID {
		t.Fatalf("forms %v", h.forms)
	}
}

func TestResponsiveTable(t *testing.T) {
	p := fixtureNamed(t, "table.json")
	h := newHarness(t, &p)
	h.v.Select("T-1")
	narrow := ansi.Strip(h.view(32, 16))
	if !strings.Contains(narrow, "Fix login") || !strings.Contains(narrow, "Status:") {
		t.Fatal(narrow)
	}
	wide := ansi.Strip(h.view(100, 24))
	if strings.Contains(wide, "Status:") || h.v.Selected() != "T-1" {
		t.Fatal(wide)
	}
	p.Blocks = nil
	p.Markup = nil
	p.Actions = nil
	p.Classes = nil
	p.Props["footer"] = "Create a ticket."
	h = newHarness(t, &p)
	got := ansi.Strip(h.view(80, 19))
	if !strings.Contains(got, "Create a ticket.") || strings.Contains(got, "Nothing here") || strings.Contains(got, "Priority") {
		t.Fatal(got)
	}
}

func TestRulerDoesNotOverwriteDecember(t *testing.T) {
	v := timeline{start: time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC), perCell: 1}
	if len(v.axis(80)) != 0 {
		t.Fatal("empty timeline has an axis")
	}
	v.from = v.start
	got := ansi.Strip(v.axis(80)[0])
	if strings.Contains(got, "DecJan") || !strings.Contains(got, "Jan 2027") {
		t.Fatal(got)
	}
}
