package keel

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net/url"
	"slices"
	"strings"

	halyard "github.com/sourcehaven-bv/halyard/go"
	"github.com/sourcehaven-bv/halyard/go/domain/baseline"
	"github.com/sourcehaven-bv/halyard/go/domain/page"

	"github.com/sourcehaven-bv/halyard-components/go/vocab"
)

// The classes of the blocks on a page. Each kind of thing has its own, so
// a page can hold rows of more than one kind.
const (
	clTask, clTopic, clTalk, clPerson, clSoon, clLink = "task", "topic", "talk", "person", "soon", "link"
)

// builder collects one page. Actions are added once by id.
type builder struct {
	*halyard.Page
	root *page.Node
}

func newPage(path, title, lens string) *builder {
	return &builder{&halyard.Page{Halyard: halyard.Version, Path: path, Title: title, Lens: lens,
		Classes: map[string]halyard.Class{}}, &page.Node{}}
}

func (b *builder) add(n ...*page.Node) { b.root.Children = append(b.root.Children, n...) }

func (b *builder) act(as ...halyard.Action) {
	for _, a := range as {
		if !slices.ContainsFunc(b.Actions, func(o halyard.Action) bool { return o.ID == a.ID }) {
			b.Actions = append(b.Actions, a)
		}
	}
}

func (b *builder) build() (*halyard.Page, error) {
	b.Blocks, b.Markup = page.Flatten(b.root)
	if b.Blocks == nil {
		b.Blocks = []halyard.Block{}
	}
	if err := page.Validate(b.Page); err != nil {
		return nil, fmt.Errorf("keel: built an invalid page: %w", err)
	}
	raw, err := json.Marshal(b.Page)
	if err != nil {
		return nil, err
	}
	h := fnv.New64a()
	_, _ = h.Write(raw)
	b.Position = fmt.Sprintf("p%012x", h.Sum64()&0xffffffffffff)
	return b.Page, nil
}

func block(b halyard.Block) *page.Node { return &page.Node{Block: &b} }

func markup(m halyard.Markup, children ...*page.Node) *page.Node {
	return &page.Node{Markup: &m, Children: children}
}

func section(id, label string, children ...*page.Node) *page.Node {
	return markup(halyard.Markup{ID: id, Kind: vocab.TypeSection, Label: label}, children...)
}

// group is a lane, a card or a table group with a count and a summary.
func group(id, label, summary string, children ...*page.Node) *page.Node {
	return markup(halyard.Markup{ID: id, Kind: vocab.TypeGroupV1, Label: label,
		Props: vocab.GroupV1{Count: int64(len(children)), Summary: summary}.Encode()}, children...)
}

func text(id, label, value string) *page.Node {
	return block(halyard.Block{ID: id, Type: vocab.TypeTextV1, Label: label, Props: vocab.TextV1{Text: value}.Encode()})
}

func field(key, label, value string) baseline.Field {
	return baseline.Field{Field: key, Label: label, Value: value}
}

// dateField is a day: value for people, raw as YYYY-MM-DD.
func dateField(key, label, value, raw string) baseline.Field {
	if raw == "" {
		return field(key, label, value)
	}
	return baseline.Field{Field: key, Label: label, Value: value, Raw: raw, Kind: "date"}
}

// shown leaves out the fields without a value.
func shown(fields ...baseline.Field) []baseline.Field {
	return slices.DeleteFunc(fields, func(f baseline.Field) bool { return f.Value == "" })
}

func choices(values []string) []baseline.Choice {
	out := make([]baseline.Choice, len(values))
	for i, v := range values {
		out[i] = baseline.Choice{Value: v, Label: v}
	}
	return out
}

func input(label string, in baseline.InputV1) *page.Node {
	return block(halyard.Block{ID: "in:" + in.Name, Type: baseline.TypeInputV1, Label: label, Props: in.Encode()})
}

func form(id, label string, v map[string]string, inputs ...*page.Node) *page.Node {
	return markup(halyard.Markup{ID: id, Kind: baseline.TypeFormV1, Label: label, V: v}, inputs...)
}

func onMarkup(id string) halyard.Scope {
	return halyard.Scope{Level: halyard.LevelMarkup, Target: &halyard.Target{ID: id}}
}

func onClass(class string) halyard.Scope {
	return halyard.Scope{Level: halyard.LevelBlock, Target: &halyard.Target{Selector: map[string]string{"class": class}}}
}

func onBlock(id string) halyard.Scope {
	return halyard.Scope{Level: halyard.LevelBlock, Target: &halyard.Target{ID: id}}
}

var onPage = halyard.Scope{Level: halyard.LevelPage}

// open is an action that opens a page.
func open(id, label, to string, sc halyard.Scope) halyard.Action {
	return halyard.Action{ID: id, Label: label, Kind: halyard.KindOpen, To: to, Prefetch: halyard.PrefetchIntent, Scope: sc}
}

// ask is an action that opens a form as a task (core 6.5).
func ask(id, label, to string, sc halyard.Scope) halyard.Action {
	a := open(id, label, to, sc)
	a.Intent = halyard.IntentTask
	return a
}

func primary(a halyard.Action) halyard.Action { a.Weight = "main"; return a }

func keyed(a halyard.Action, key string) halyard.Action { a.Key = key; return a }

func submit(id, label string, sc halyard.Scope, touches ...string) halyard.Action {
	return halyard.Action{ID: id, Label: label, Kind: halyard.KindSubmit, Scope: sc, Touches: touches}
}

// remove is a delete that asks first.
func remove(name string, touches ...string) halyard.Action {
	a := submit("delete", "Delete", onPage, touches...)
	a.Weight = "danger"
	a.Confirm = "Delete " + name + "? This cannot be undone."
	return a
}

// formSubmit is the submit button of a form.
func formSubmit(id, label, formID string, touches ...string) halyard.Action {
	a := primary(submit(id, label, onMarkup(formID), touches...))
	a.Form = formID
	return a
}

// cellEdit edits field fld in the cell (vocabulary 5.2). A client without
// inline edits sends no value, and the server then asks on a page.
func cellEdit(class, fld, label string, e vocab.Edit) halyard.Action {
	a := submit(fld, label, halyard.Scope{Level: halyard.LevelField, Field: fld,
		Target: &halyard.Target{Selector: map[string]string{"class": class}}}, fld)
	a.Optimistic = "set"
	a.Props = halyard.Props{"edit": e.Encode()}
	return a
}

func icon(name string) []halyard.Decoration {
	if d, ok := vocab.Icon(name); ok {
		return []halyard.Decoration{d}
	}
	return nil
}

func looks(ls ...vocab.Look) []halyard.Decoration {
	if d, ok := vocab.Looks(ls); ok {
		return []halyard.Decoration{d}
	}
	return nil
}

// toolbar is a query form: the values are in the page's own query.
func (b *builder) toolbar(u *url.URL, inputs ...*page.Node) {
	b.add(form("form:find", "Find", nil, inputs...))
	a := open("find", "Show", u.Path, onMarkup("form:find"))
	a.Form = "form:find"
	b.act(a)
}

func searchInput(u *url.URL, label string) *page.Node {
	return input(label, baseline.InputV1{Name: "q", Value: u.Query().Get("q")})
}

func filterInput(u *url.URL, name, label string, values []string) *page.Node {
	return input(label, baseline.InputV1{Name: name, Input: "multichoice", Values: known(u.Query()[name], values), Choices: choices(values)})
}

// known keeps the values that are in allowed.
func known(values, allowed []string) []string {
	var out []string
	for _, v := range values {
		if slices.Contains(allowed, v) && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// picked reports whether v passes filter name of the query.
func picked(q url.Values, name, v string) bool {
	vs := q[name]
	return len(vs) == 0 || slices.Contains(vs, v)
}

// wanted is the search text of the query, for matches.
func wanted(q url.Values) string { return strings.ToLower(strings.TrimSpace(q.Get("q"))) }

// matches reports whether one of texts holds q, the wanted text.
func matches(q string, texts ...string) bool {
	return q == "" || strings.Contains(strings.ToLower(strings.Join(texts, "\n")), q)
}

func columns(cs ...string) halyard.Props {
	t := vocab.TableV1{}
	for i := 0; i+1 < len(cs); i += 2 {
		c := vocab.Column{Field: cs[i], Label: cs[i+1], Align: vocab.ColumnAlignStart}
		if cs[i] == "value" || cs[i] == "chance" {
			c.Align = vocab.ColumnAlignEnd
		}
		t.Columns = append(t.Columns, c)
	}
	return t.Encode()
}

// autosave saves the input when the user leaves it (core 6.5.4).
func autosave(a halyard.Action) halyard.Action { a.Weight, a.Commit = "", "change"; return a }
