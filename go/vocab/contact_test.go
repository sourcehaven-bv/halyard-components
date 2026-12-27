package vocab_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	halyard "github.com/sourcehaven-bv/halyard/go"

	"github.com/sourcehaven-bv/halyard-components/go/vocab"
)

func TestChannelLinksVectors(t *testing.T) {
	b, err := os.ReadFile("../../fixtures/contact/channels.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Cases []struct {
			Kind, Value string
			Links       []string
		}
	}
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Cases) == 0 {
		t.Fatal("no vectors")
	}
	for _, c := range v.Cases {
		if got := vocab.ChannelLinks(vocab.Channel{Kind: c.Kind, Value: c.Value}); !slices.Equal(got, c.Links) {
			t.Errorf("%s %q: %v, want %v", c.Kind, c.Value, got, c.Links)
		}
	}
	long := strings.Repeat("a", 320) + "@example.org"
	if got := vocab.ChannelLinks(vocab.Channel{Kind: "email", Value: long}); got != nil {
		t.Errorf("a long address opens %v", got)
	}
}

func TestActionCheck(t *testing.T) {
	good := func() *halyard.Action {
		return &halyard.Action{ID: "done", Kind: halyard.KindSubmit, Label: "Mark as done", Scope: halyard.Scope{Level: halyard.LevelBlock},
			Props: map[string]any{"check": map[string]any{"field": "status", "on": "Done"}}}
	}
	if c, ok := vocab.ActionCheck(good()); !ok || c.Field != "status" || c.On != "Done" {
		t.Errorf("check = %+v %v", c, ok)
	}
	for name, change := range map[string]func(*halyard.Action){
		"open":    func(a *halyard.Action) { a.Kind = "open" },
		"confirm": func(a *halyard.Action) { a.Confirm = "Sure?" },
		"many":    func(a *halyard.Action) { a.Many = true },
		"form":    func(a *halyard.Action) { a.Form = "f" },
		"field":   func(a *halyard.Action) { a.Scope.Level = halyard.LevelField },
		"string":  func(a *halyard.Action) { a.Props["check"] = "status" },
		"no on":   func(a *halyard.Action) { a.Props["check"] = map[string]any{"field": "status"} },
	} {
		a := good()
		change(a)
		if _, ok := vocab.ActionCheck(a); ok {
			t.Errorf("%s: is a check", name)
		}
	}
	if _, ok := vocab.ActionCheck(nil); ok {
		t.Error("nil is a check")
	}
}

func TestCheckValue(t *testing.T) {
	for _, c := range []struct {
		in              map[string]any
		done, given, ok bool
	}{
		{nil, false, false, true},
		{map[string]any{"done": "true"}, true, true, true},
		{map[string]any{"done": "false"}, false, true, true},
		{map[string]any{"done": true}, false, true, false},
		{map[string]any{"done": "yes"}, false, true, false},
	} {
		if d, g, ok := vocab.CheckValue(c.in); d != c.done || g != c.given || ok != c.ok {
			t.Errorf("%v: %v %v %v", c.in, d, g, ok)
		}
	}
}
