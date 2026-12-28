package vocab

import halyard "github.com/sourcehaven-bv/halyard/go"

// ActionCheck returns the check of block action a, from
// Action.props.check (vocabulary 5.6). It fails, and the client draws the
// plain action, when a is not a block action of kind submit, has a
// confirm question, a form or many, or props.check lacks a field or an on
// value. Whether it applies to a block is the class's call (core 6.3).
func ActionCheck(a *halyard.Action) (Check, bool) {
	if a == nil || a.Kind != halyard.KindSubmit || a.Scope.Level != halyard.LevelBlock || a.Confirm != "" || a.Form != "" || a.Many {
		return Check{}, false
	}
	raw, ok := a.Props["check"].(map[string]any)
	if !ok {
		return Check{}, false
	}
	c := CheckFromValue(raw)
	return c, c.Field != "" && c.On != ""
}

// CheckValue reads the wanted state of a check submit from values.done
// (vocabulary 5.6). given is false when the submit has no value: the
// server then asks with needs_input. ok is false for any other value than
// "true" or "false": the server refuses it at /values/done.
func CheckValue(values map[string]any) (done, given, ok bool) {
	v, has := values["done"]
	if !has {
		return false, false, true
	}
	switch v {
	case "true":
		return true, true, true
	case "false":
		return false, true, true
	}
	return false, true, false
}
