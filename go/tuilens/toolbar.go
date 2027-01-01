package tuilens

import (
	"github.com/sourcehaven-bv/halyard-components/go/vocab"
	halyard "github.com/sourcehaven-bv/halyard/go"
	"github.com/sourcehaven-bv/halyard/go/domain/action"
	"github.com/sourcehaven-bv/halyard/go/domain/baseline"
)

// toolbarInputs are the input kinds of a toolbar form (vocabulary 5.1).
var toolbarInputs = map[string]bool{
	"text": true, "choice": true, action.InputMultichoice: true,
	"date": true, "number": true, action.InputBoolean: true,
}

// toolbarForm returns the id of the toolbar form of page p, or "": its
// first query form, when every input of it is a toolbar kind and it is
// not the period controls (vocabulary 5.1). The core client draws that
// form as the filter line, which `/` opens, so a table, board or timeline
// claims it and the page keeps its lens.
func toolbarForm(p *halyard.Page) string {
	res, err := action.NewResolver(p)
	if err != nil {
		return ""
	}
	for i := range p.Markup {
		id := p.Markup[i].ID
		query := false
		view, anchor := "view", "anchor"
		for _, a := range res.FormActions(id) {
			if action.IsQueryForm(a) {
				query = true
				if a.Props["role"] == "period" {
					bindings, _ := a.Props["bindings"].(map[string]any)
					view, _ = bindings["view"].(string)
					anchor, _ = bindings["anchor"].(string)
				}
				break
			}
		}
		if !query {
			continue
		}
		names := map[string]bool{}
		for _, b := range res.FormInputs(id) {
			in, _, _ := baseline.DecodeInputV1(b.Props)
			if !toolbarInputs[in.Input] {
				return ""
			}
			names[in.Name] = true
		}
		if view != anchor && names[view] && names[anchor] {
			return ""
		}
		return id
	}
	return ""
}

// The host opens the first query with /. Planning pages can also
// offer a second query (e.g. sources or scale), reached through F2.
// Leave unsupported pages to the outline so every input stays reachable.
type planForm struct{ id, label string }

func planningForms(p *halyard.Page) []planForm {
	if p.Lens != vocab.TypeCalendarV1 && p.Lens != vocab.TypeTimelineV1 {
		return nil
	}
	res, err := action.NewResolver(p)
	if err != nil {
		return nil
	}
	var forms []planForm
	for _, m := range p.Markup {
		acts := res.FormActions(m.ID)
		if len(acts) == 0 {
			continue
		}
		if m.Parent != "" || len(forms) >= 2 || len(acts) != 1 || !action.IsQueryForm(acts[0]) {
			return nil
		}
		for _, b := range res.FormInputs(m.ID) {
			in, _, _ := baseline.DecodeInputV1(b.Props)
			if !toolbarInputs[in.Input] {
				return nil
			}
		}
		forms = append(forms, planForm{m.ID, acts[0].Label})
	}
	return forms
}
