package tuilens

import (
	"strings"
	"testing"
)

func TestIdleSelection(t *testing.T) {
	old := disp()
	t.Cleanup(func() { setDisplay(old) })
	setDisplay(Display{})
	sel := highlight("row", true, 5)
	if selSGR == "" || !strings.HasPrefix(sel, selSGR) {
		t.Fatalf("selSGR %q does not start %q", selSGR, sel)
	}
	if got := idle(sel, true); got != sel {
		t.Fatalf("focused pane changed: %q", got)
	}
	got := idle(sel, false)
	if strings.Contains(got, selSGR) || !strings.Contains(got, idleSGR) {
		t.Fatalf("unfocused pane: %q", got)
	}
}

func TestSelectionPalette(t *testing.T) {
	old := disp()
	t.Cleanup(func() { setDisplay(old) })
	sel := highlight("row", true, 5)
	for light, want := range map[bool]string{true: lightSelection, false: darkSelection} {
		setDisplay(Display{Profile: testDisplay.Profile, Light: light})
		if got := idle(sel, true); got != want+strings.TrimPrefix(sel, selSGR) || !strings.Contains(want, "48;") {
			t.Errorf("focused selection: %q", got)
		}
		if got := idle(sel, false); !strings.Contains(got, idleSGR) {
			t.Errorf("inactive selection: %q", got)
		}
	}
}
