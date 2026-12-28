package keel

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	halyard "github.com/sourcehaven-bv/halyard/go"
	"github.com/sourcehaven-bv/halyard/go/client"
	"github.com/sourcehaven-bv/halyard/go/domain/manifest"

	"github.com/sourcehaven-bv/halyard-components/go/vocab"
)

// testNow is a Friday.
var testNow = time.Date(2026, 12, 4, 9, 41, 0, 0, time.UTC)

func newApp() *Server { return New(func() time.Time { return testNow }) }

// clients returns a client that draws the whole vocabulary and one that
// draws only the baseline. The handler validates every page it sends.
func clients(t *testing.T, s *Server) []*client.Client {
	t.Helper()
	h, err := Handler(s)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	full, err := manifest.NewCaps(append([]string{halyard.NavCap}, vocab.Names...)...)
	if err != nil {
		t.Fatal(err)
	}
	var out []*client.Client
	for _, caps := range []manifest.Caps{full, {}} {
		c, err := client.New(srv.URL, srv.Client(), "")
		if err != nil {
			t.Fatal(err)
		}
		c.SetCaps(caps)
		out = append(out, c)
	}
	return out
}

func get(t *testing.T, s *Server, path string) *halyard.Page {
	t.Helper()
	p, err := (views{s.st}).page(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return p
}

func send(t *testing.T, s *Server, sub halyard.Submit) *halyard.Outcome {
	t.Helper()
	out, err := s.Submit(context.Background(), &sub, manifest.Caps{})
	if err != nil {
		t.Fatalf("%s on %s: %v", sub.Action, sub.Path, err)
	}
	return out
}

// act submits as a client does: with the tokens of the touched fields.
func act(t *testing.T, s *Server, path, action, subject string, values map[string]any) *halyard.Outcome {
	t.Helper()
	p := get(t, s, path)
	if subject == "" {
		subject = p.Subject // as clients do for a page action
	}
	sub := halyard.Submit{Path: path, Position: p.Position, Action: action, Subject: subject, Values: values}
	var v map[string]string
	for _, b := range p.Blocks {
		if b.ID == subject {
			v = b.V
		}
	}
	for _, m := range p.Markup {
		if m.ID == subject {
			v = m.V
		}
	}
	for _, a := range p.Actions {
		if a.ID != action {
			continue
		}
		for _, f := range a.Touches {
			if tok, ok := v[f]; ok {
				if sub.Preconditions == nil {
					sub.Preconditions = map[string]string{}
				}
				sub.Preconditions[f] = tok
			}
		}
	}
	return send(t, s, sub)
}

func stored(t *testing.T, o *halyard.Outcome) *halyard.Outcome {
	t.Helper()
	if o.Outcome != halyard.Stored {
		t.Fatalf("refused: %+v to %q", o.Refused, o.To)
	}
	return o
}

func refusedWith(t *testing.T, o *halyard.Outcome, code, path string) {
	t.Helper()
	if o.Outcome != halyard.Refused || o.Refused[0].Code != code || o.Refused[0].Path != path {
		t.Fatalf("got %s %+v, want %s at %q", o.Outcome, o.Refused, code, path)
	}
}

// TestEveryPage follows every open action from the menu and the home page.
// Each page must exist, be valid and pass the shape check of its lens.
func TestEveryPage(t *testing.T) {
	s := newApp()
	cs := clients(t, s)
	queue := []string{"/", menuPath, "/search?q=noor", "/tasks?status=Done&q=a", "/calendar?view=week&anchor=2026-12-04", "/calendar?view=x&anchor=y",
		"/tasks/t1/done", "/tasks/new?among=p5&among=p8&title=Call+Sam", "/tasks/new?among=x&person=y&due=z&time=" + strings.Repeat("9", 400)}
	seen := map[string]bool{}
	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		if seen[path] || strings.HasPrefix(path, "/calendar?view=month") && len(seen) > 400 {
			continue
		}
		seen[path] = true
		p := get(t, s, path)
		for i, c := range cs {
			if q, err := c.Page(context.Background(), path); err != nil {
				t.Errorf("client %d: %s: %v", i, path, err)
			} else if i == 0 && q.Lens != p.Lens {
				t.Errorf("%s: lens %q", path, q.Lens)
			}
		}
		if ok, code := vocab.CheckLens(p); !ok {
			t.Errorf("%s: %s", path, code)
		}
		if len(p.Facts) > 4 {
			t.Errorf("%s has %d facts", path, len(p.Facts))
		}
		if strings.HasPrefix(path, "/calendar?") {
			continue // its period actions go on for ever
		}
		for _, a := range p.Actions {
			if a.Kind != halyard.KindOpen || a.Form != "" {
				continue
			}
			if !strings.Contains(a.To, "{id}") {
				queue = append(queue, a.To)
				continue
			}
			for _, b := range p.Blocks {
				if tg := a.Scope.Target; tg != nil && tg.Selector["class"] == b.Class && b.Class != "" {
					queue = append(queue, strings.ReplaceAll(a.To, "{id}", b.ID))
				}
			}
		}
	}
	for _, want := range []string{"/people", "/tasks", "/calendar", "/about", "/people/p1", "/people/p1/private", "/people/p1/edit", "/talks/k1", "/talks/k1/close",
		"/talks/k1/edit", "/talks/k10", "/tasks/t1", "/tasks/t1/edit", "/tasks/t1/edit/due", "/tasks/new", "/people/new", "/talks/new?person=p1"} {
		if !seen[want] {
			t.Errorf("no action leads to %s", want)
		}
	}
	for _, path := range []string{"/nope", "/tasks/t999", "/tasks/t1/x", "/people/", "/people/k1", "//x", "/talks/k10/close", "/people/p1/private/x"} {
		if _, err := s.Page(context.Background(), path, manifest.Caps{}); err == nil {
			t.Errorf("%s exists", path)
		}
	}
}

func TestPhoneTabs(t *testing.T) {
	entries, quick := 0, 0
	for _, a := range get(t, newApp(), menuPath).Actions {
		if a.Weight != "main" {
			continue
		}
		if a.Scope.Level == halyard.LevelPage {
			quick++
		} else {
			entries++
		}
	}
	if entries != 2 || quick > 3 {
		t.Errorf("%d main entries and %d quick actions", entries, quick)
	}
}

func TestQuickAdd(t *testing.T) {
	s := newApp()
	add := func(line string) *task {
		t.Helper()
		return s.st.task(stored(t, act(t, s, "/", "add", "form:add", map[string]any{"title": line})).Focus)
	}
	// testNow is a Friday.
	for line, want := range map[string]task{
		"Call Noor friday 14:00":              {title: "Call Noor", person: "p1", whose: mine, due: "2026-12-11", time: "14:00"},
		"Buy flowers for Ines on Monday":      {title: "Buy flowers for Ines", person: "p6", whose: mine, due: "2026-12-07"},
		"waiting for Daan's outline tomorrow": {title: "waiting for Daan's outline", person: "p2", whose: theirs, due: "2026-12-05"},
		"Ring Sam Linden at 18:00":            {title: "Ring Sam Linden", person: "p8", whose: mine, due: "2026-12-04", time: "18:00"},
		"Fix the 25:00 bug":                   {title: "Fix the 25:00 bug", whose: mine},
	} {
		got := *add(line)
		if got.title != want.title || got.person != want.person || got.whose != want.whose || got.due != want.due || got.time != want.time {
			t.Errorf("%q gives %+v", line, got)
		}
	}
	n := len(s.st.tasks)
	o := act(t, s, "/", "add", "form:add", map[string]any{"title": "Call Sam tomorrow"})
	refusedWith(t, o, halyard.CodeNeedsInput, "")
	p := get(t, s, o.To)
	raw, _ := json.Marshal(p)
	if len(s.st.tasks) != n || p.Title != "Which Sam?" || !strings.Contains(string(raw), "Sam Okoro, Finance") || strings.Contains(string(raw), "Noor") {
		t.Errorf("asks with %s", raw)
	}
	refusedWith(t, act(t, s, "/", "add", "form:add", map[string]any{"title": "tomorrow 10:00"}), halyard.CodeInvalid, "/values/title")
}

func TestTickOffAndUndoOnToday(t *testing.T) {
	s := newApp()
	for on, want := range map[string]string{"true": done, "false": todo} {
		stored(t, act(t, s, "/", "done", "t3", map[string]any{"done": on}))
		if s.st.task("t3").status != want {
			t.Errorf("done=%s gives %s", on, s.st.task("t3").status)
		}
	}
	refusedWith(t, act(t, s, "/", "done", "t3", map[string]any{"done": "yes"}), halyard.CodeInvalid, "/values/done")
	o := act(t, s, "/", "done", "t3", nil)
	refusedWith(t, o, halyard.CodeNeedsInput, "")
	stored(t, act(t, s, o.To, "done", "form:ask", map[string]any{"done": "true"}))
}

// TestConversation runs a one-to-one from the first topic to the next one.
func TestConversation(t *testing.T) {
	s := newApp()
	const path = "/talks/k1"
	stored(t, act(t, s, path, "discussed", "o1", map[string]any{"done": "true"}))
	stored(t, act(t, s, path, "add-topic", "form:topic", map[string]any{"text": "The offsite"}))
	stored(t, act(t, s, path, "add-promise", "form:promise", map[string]any{"title": "Share the list monday", "whose": theirs}))
	stored(t, act(t, s, path, "notes", "form:notes", map[string]any{"notes": "Good talk."}))
	last := s.st.tasks[len(s.st.tasks)-1]
	if last.title != "Share the list" || last.person != "p1" || last.talk != "k1" || last.whose != theirs || last.due != "2026-12-07" {
		t.Errorf("promise %+v", last)
	}
	refusedWith(t, act(t, s, path+"/close", "close", "form:close", map[string]any{"next": "2026-12-01"}), halyard.CodeInvalid, "/values/next")
	o := stored(t, act(t, s, path+"/close", "close", "form:close", map[string]any{"next": "2026-12-11", "time": "14:00"}))
	if o.Notice != "Three topics and three promises carry over to Friday 11 December." {
		t.Errorf("notice %q", o.Notice)
	}
	n := s.st.nextTalk(s.st.person("p1"))
	if n == nil || n.day != "2026-12-11" || n.time != "14:00" || !s.st.talk("k1").closed || s.st.talk("k1").notes != "Good talk." {
		t.Fatalf("next %+v", n)
	}
	// The open topics are on the next one, the discussed one stays with this one.
	next, past := get(t, s, "/talks/"+n.id), get(t, s, path)
	if has(next, "o1") || !has(next, "o2") || !has(past, "o1") || has(past, "o2") {
		t.Error("the topics are on the wrong conversation")
	}
}

func has(p *halyard.Page, id string) bool {
	for _, b := range p.Blocks {
		if b.ID == id {
			return true
		}
	}
	return false
}

// TestPrivateTopics: their text is on their own page only.
func TestPrivateTopics(t *testing.T) {
	s := newApp()
	secret := s.st.topic("o4").text
	for _, path := range []string{"/", menuPath, "/people", "/people/p1", "/talks/k1", "/talks/k1/close", "/talks/k10", "/tasks", "/calendar", "/search?q=interviews+changed"} {
		if raw, _ := json.Marshal(get(t, s, path)); strings.Contains(string(raw), secret) {
			t.Errorf("%s holds a private topic", path)
		}
	}
	if !has(get(t, s, "/people/p1/private"), "o4") {
		t.Error("the private page leaves it out")
	}
	for _, path := range []string{"/people/p1/private", "/people/p1/private?x=1", "/people/p1/%70rivate"} {
		stored(t, act(t, s, path, "add-private-topic", "form:topic", map[string]any{"text": "Say thanks"}))
		if x := s.st.topics[len(s.st.topics)-1]; !x.private || x.person != "p1" {
			t.Errorf("added on %s: %+v", path, x)
		}
	}
	// A private topic that was discussed is still private.
	stored(t, act(t, s, "/people/p1/private", "discussed", "o4", map[string]any{"done": "true"}))
	if has(get(t, s, "/talks/k1"), "o4") {
		t.Error("a discussed private topic shows on the conversation")
	}
	stored(t, act(t, s, "/people/p2/private", "share-topic", "o11", nil))
	if !has(get(t, s, "/talks/k3"), "o11") {
		t.Error("a shared topic is not on the conversation")
	}
}

// A private topic that was discussed stays on the private page.
func TestPrivateTopicStaysInReach(t *testing.T) {
	s := newApp()
	const path = "/people/p1/private"
	stored(t, act(t, s, path, "discussed", "o4", map[string]any{"done": "true"}))
	if !has(get(t, s, "/people/p1"), "private") || !has(get(t, s, path), "o4") {
		t.Error("the ticked topic is out of reach")
	}
	stored(t, act(t, s, path, "discussed", "o4", map[string]any{"done": "false"}))
	if s.st.topic("o4").talk != "" {
		t.Error("the box does not undo it")
	}
	stored(t, act(t, s, path, "discussed", "o4", map[string]any{"done": "true"}))
	stored(t, act(t, s, "/talks/k1/close", "close", "form:close", nil))
	if !has(get(t, s, "/people/p1"), "private") || !has(get(t, s, path), "o4") {
		t.Error("the topic of a closed conversation is out of reach")
	}
}

// A check takes "true" or "false", and asks when a client sends no value.
func TestChecks(t *testing.T) {
	for _, c := range []struct{ path, action, id, ask string }{
		{"/", "done", "t3", "/tasks/t3/done"},
		{"/talks/k1", "discussed", "o1", "/topics/o1/done?talk=k1"},
		{"/people/p1/private", "discussed", "o4", "/topics/o4/done"},
	} {
		s := newApp()
		for _, bad := range []any{true, 5, "", "yes"} {
			refusedWith(t, act(t, s, c.path, c.action, c.id, map[string]any{"done": bad}), halyard.CodeInvalid, "/values/done")
		}
		o := act(t, s, c.path, c.action, c.id, nil)
		refusedWith(t, o, halyard.CodeNeedsInput, "")
		if o.To != c.ask {
			t.Errorf("asks at %q, want %q", o.To, c.ask)
		}
		stored(t, act(t, s, o.To, c.action, "form:ask", map[string]any{"done": "true"}))
		if x := s.st.topic(c.id); x != nil && x.talk != "k1" {
			t.Errorf("%s is discussed in %q", c.id, x.talk)
		}
	}
	s := newApp()
	if raw, _ := json.Marshal(get(t, s, "/topics/o4/done")); strings.Contains(string(raw), s.st.topic("o4").text) {
		t.Error("the question shows a private topic")
	}
}

// The box that ticks a promise off also undoes it, on each page that lists it.
func TestTickUndo(t *testing.T) {
	for _, path := range []string{"/", "/tasks", "/people/p2", "/talks/k3"} {
		s := newApp()
		stored(t, act(t, s, path, "done", "t3", map[string]any{"done": "true"}))
		stored(t, act(t, s, path, "done", "t3", map[string]any{"done": "false"}))
	}
}

// A conversation that nobody closed asks for it, and is not the next one.
func TestUnclosedConversation(t *testing.T) {
	at := testNow
	s := New(func() time.Time { return at })
	at = at.AddDate(0, 0, 1)
	p := s.st.person("p1")
	if s.st.nextTalk(p) != nil || s.st.soon(p) {
		t.Error("the conversation of yesterday still counts as planned")
	}
	if !has(get(t, s, "/"), "k1") || !has(get(t, s, "/people/p1"), "k1") {
		t.Error("nothing asks to close it")
	}
	if got := s.st.rhythmText(p); !strings.Contains(got, "The conversation of yesterday is not closed yet.") || strings.Contains(got, "next time is") {
		t.Errorf("rhythm %q", got)
	}
	stored(t, act(t, s, "/talks/k1/close", "close", "form:close", nil))
	at = at.AddDate(0, 0, 6)
	if !s.st.soon(p) {
		t.Error("the rhythm does not go on")
	}
}

// A change to a conversation needs the tokens of the page it was made on.
func TestStaleConversation(t *testing.T) {
	s := newApp()
	for path, action := range map[string]string{"/talks/k1": "delete", "/talks/k10": "reopen"} {
		p := get(t, s, path)
		sub := halyard.Submit{Path: path, Position: p.Position, Action: action, Subject: p.Subject}
		if o := send(t, s, sub); o.Outcome != halyard.Refused || o.Refused[0].Code != halyard.CodeInvalid {
			t.Errorf("%s without tokens: %+v", action, o)
		}
		sub.Preconditions = map[string]string{"day": token("2020-01-01"), "closed": token("false")}
		if action == "delete" {
			delete(sub.Preconditions, "closed")
		} else {
			delete(sub.Preconditions, "day")
		}
		if o := send(t, s, sub); o.Outcome != halyard.Refused || o.Refused[0].Code != halyard.CodeStale {
			t.Errorf("%s with old tokens: %+v", action, o)
		}
	}
}

func TestPromiseOfSomebodyElse(t *testing.T) {
	s := newApp()
	in := map[string]any{"title": "Read the draft", "whose": mine, "person": "p1"}
	stored(t, act(t, s, "/tasks/t3/edit", "save-task", "form:task", in))
	if x := s.st.task("t3"); x.person != "p1" || x.talk != "" {
		t.Errorf("%+v", x)
	}
}

func TestUnsafeText(t *testing.T) {
	s := newApp()
	for _, bad := range []string{"a\u202eb", "a\u2028b", "a\u2066b", "a\x00b"} {
		refusedWith(t, act(t, s, "/", "add", "form:add", map[string]any{"title": bad}), halyard.CodeInvalid, "/values/title")
	}
}

// The newest moments count when a person has more than a client draws.
func TestManyMoments(t *testing.T) {
	s := newApp()
	for range 100 {
		s.st.talks = append(s.st.talks, &talk{id: s.st.id("k"), person: "p1", kind: "Call", day: "2026-12-03", closed: true})
	}
	for _, b := range get(t, s, "/people/p1").Blocks {
		if r, _, _ := vocab.DecodeRhythmV1(b.Props); b.Type == vocab.TypeRhythmV1 && (len(r.Moments) != maxMoments || r.Moments[0].At != "2026-12-03") {
			t.Errorf("%d moments", len(r.Moments))
		}
	}
}

// The largest pages stay quick, also with the longest query.
func TestWorstCase(t *testing.T) {
	s := newApp()
	for len(s.st.tasks) < maxThings {
		s.st.tasks = append(s.st.tasks, &task{id: s.st.id("t"), title: strings.Repeat("x", maxTitle), notes: strings.Repeat("y", maxText), status: todo, whose: mine, person: "p1"})
	}
	if _, err := (views{s.st}).page("/tasks?q=" + strings.Repeat("a", maxPath)); err == nil {
		t.Error("a path over the limit is a page")
	}
	start := time.Now()
	for _, path := range []string{"/tasks", "/search?q=y", "/people/p1", "/tasks?" + strings.Repeat("whose=I+promised&", 400) + "q=y"} {
		get(t, s, path)
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("four pages took %s", d)
	}
}

func TestDeletePerson(t *testing.T) {
	s := newApp()
	stored(t, act(t, s, "/people/p1", "delete", "", nil))
	for _, x := range s.st.tasks {
		if x.person == "p1" {
			t.Error("a promise is left")
		}
	}
	for _, x := range s.st.topics {
		if x.person == "p1" {
			t.Error("a topic is left")
		}
	}
	for _, x := range s.st.talks {
		if x.person == "p1" {
			t.Error("a conversation is left")
		}
	}
	for len(s.st.people) > 0 {
		stored(t, act(t, s, "/people/"+s.st.people[0].id, "delete", "", nil))
	}
	s.st.tasks = nil
	for _, path := range []string{"/", "/people", "/tasks", "/calendar", menuPath, "/talks/new", "/tasks/new"} {
		if _, err := (views{s.st}).page(path); err != nil {
			t.Errorf("%s without people: %v", path, err)
		}
	}
}

func TestRhythm(t *testing.T) {
	s := newApp()
	p := s.st.person("p7") // every week, last spoke nine days ago
	if !s.st.soon(p) {
		t.Fatal("not due")
	}
	stored(t, act(t, s, "/", "not-now", "p7", nil))
	if s.st.soon(p) || p.notNow != "2026-12-11" {
		t.Errorf("still due, not now until %q", p.notNow)
	}
	if s.st.soon(s.st.person("p1")) {
		t.Error("a person with a planned conversation is due")
	}
}

func TestMoves(t *testing.T) {
	s := newApp()
	stored(t, act(t, s, "/calendar", "move-talk", "k3", map[string]any{"start": "2026-12-09", "end": "2026-12-09"}))
	if k := s.st.talk("k3"); k.day != "2026-12-09" || k.time != "10:00" {
		t.Errorf("moved to %s %s", k.day, k.time)
	}
	stored(t, act(t, s, "/calendar", "move-talk", "k3", map[string]any{"start": "2026-12-10T11:30:00Z", "end": "2026-12-10T12:00:00Z"}))
	if k := s.st.talk("k3"); k.day != "2026-12-10" || k.time != "11:30" {
		t.Errorf("moved to %s %s", k.day, k.time)
	}
	refusedWith(t, act(t, s, "/calendar", "move-task", "t1", map[string]any{"start": "9999-01-01", "end": "9999-01-01"}), halyard.CodeInvalid, "/values/start")
}

func TestStaleChange(t *testing.T) {
	s := newApp()
	p := get(t, s, "/tasks")
	sub := halyard.Submit{Path: "/tasks", Position: p.Position, Action: "due", Subject: "t1", Field: "due", Values: map[string]any{"value": "2026-12-10"},
		Preconditions: map[string]string{"due": token("2026-12-01")}}
	o := send(t, s, sub)
	refusedWith(t, o, halyard.CodeStale, o.Refused[0].Path)
	if o.Frame == nil {
		t.Error("no frame")
	}
	sub.Preconditions["due"] = token(s.st.task("t1").due)
	stored(t, send(t, s, sub))
}

func TestForms(t *testing.T) {
	s := newApp()
	c := map[string]any{"name": "Ada Kok", "circle": "Friends", "every": "Every month", "mobile": "+31 6 5550 0001", "email": "ada@example.org", "birthday": "1990-02-28"}
	o := stored(t, act(t, s, "/people/new", "save-person", "form:person", c))
	if x := s.st.person(o.Focus); x == nil || x.birthday != "02-28" || x.every != 30 || !o.Dismiss {
		t.Errorf("stored %+v", x)
	}
	for name, bad := range map[string]string{"mobile": "call me", "email": "ada", "name": "", "circle": "Enemies", "every": "Always", "birthday": "soon"} {
		in := map[string]any{}
		for k, v := range c {
			in[k] = v
		}
		in[name] = bad
		refusedWith(t, act(t, s, "/people/new", "save-person", "form:person", in), halyard.CodeInvalid, "/values/"+name)
	}
	stored(t, act(t, s, "/talks/new?person=p5", "save-talk", "form:talk", map[string]any{"person": "p5", "kind": "Coffee", "day": "2026-12-09", "minutes": "30"}))
	in := map[string]any{"title": "Changed", "whose": mine, "person": "p5"}
	stored(t, act(t, s, "/tasks/t2/edit", "save-task", "form:task", in))
	if x := s.st.task("t2"); x.title != "Changed" || x.person != "p5" {
		t.Errorf("stored %+v", x)
	}
	in["time"] = "10:00"
	refusedWith(t, act(t, s, "/tasks/new", "save-task", "form:task", in), halyard.CodeInvalid, "/values/due")
}

func TestFull(t *testing.T) {
	s := newApp()
	for len(s.st.topics) < maxThings {
		s.st.topics = append(s.st.topics, &topic{})
	}
	refusedWith(t, act(t, s, "/tasks", "add", "form:add", map[string]any{"title": "One more"}), halyard.CodeConflict, "")
}

func TestHTTP(t *testing.T) {
	h, err := Handler(newApp())
	if err != nil {
		t.Fatal(err)
	}
	do := func(method, path, host, ctype, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host = host
		if ctype != "" {
			r.Header.Set("Content-Type", ctype)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for host, want := range map[string]int{"127.0.0.1:7730": 200, "localhost": 200, "[::1]:7730": 200, "evil.example": 403, "127.0.0.1.evil.example:7730": 403, "": 403} {
		w := do("GET", "/page?path=/tasks", host, "", "")
		if w.Code != want {
			t.Errorf("host %q: %d, want %d", host, w.Code, want)
		}
		if w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Error("answers a CORS question")
		}
	}
	body, _ := json.Marshal(map[string]any{"path": "/tasks", "action": "add", "subject": "form:add", "values": map[string]any{"title": "x"}})
	if w := do("POST", "/submit", "localhost", "text/plain", string(body)); w.Code < 400 {
		t.Errorf("a plain text submit gives %d", w.Code)
	}
	if w := do("POST", "/submit", "localhost", "application/json", string(bytes.Repeat([]byte("a"), maxBody+1))); w.Code < 400 {
		t.Errorf("a large body gives %d", w.Code)
	}
	if w := do("GET", "/page?path=/people/p1", "localhost", "", ""); w.Code != http.StatusOK || strings.Contains(w.Body.String(), "contact@1") {
		t.Errorf("a client without caps gets %d %.200s", w.Code, w.Body)
	}
}

func TestLoopbackAddresses(t *testing.T) {
	for addr, want := range map[string]bool{"127.0.0.1:7730": true, "localhost:1": true, "[::1]:7730": true, ":7730": false, "0.0.0.0:7730": false, "192.168.1.2:80": false} {
		if Loopback(addr) != want {
			t.Errorf("Loopback(%q) is not %v", addr, want)
		}
	}
}
