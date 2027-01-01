package tuilens

import (
	"github.com/charmbracelet/x/ansi"
	halyard "github.com/sourcehaven-bv/halyard/go"
	"testing"
)

func TestRowMarkers(t *testing.T) {
	for _, kind := range []string{"completion", "checkbox", "favourite", "pin", "flag", "switch"} {
		b := halyard.Block{Props: halyard.Props{"rowControl": kind}}
		if rowMarker(&b, "active") != toneDot("active") {
			t.Fatal("missing state")
		}
		b.Props["checked"] = true
		on := ansi.Strip(rowMarker(&b, ""))
		b.Props["checked"] = false
		off := ansi.Strip(rowMarker(&b, ""))
		if on == off || ansi.StringWidth(on) != 1 || ansi.StringWidth(off) != 1 {
			t.Errorf("%s: %q, %q", kind, on, off)
		}
	}
}
