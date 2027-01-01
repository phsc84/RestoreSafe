package gui

import (
	"testing"

	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/widget"
)

// A ring icon leaves nothing behind when its panel is cleared, as at each
// change of the explanations beside the editor.
func TestRingIconGoesWithItsPanel(t *testing.T) {
	theme, win := testTheme(t)
	theme.Fonts.Glyphs = true // also where the icon font is missing
	panel, err := widget.NewPanel(theme, win, 0, widget.PanelStyle{Back: theme.Palette.Surface})
	if err != nil {
		t.Fatal(err)
	}
	before := len(handlers)
	h := newStack(theme, panel, 200).icon(view.GlyphUp, theme.Palette.Warning)
	if h == 0 || handlers[h] == nil {
		t.Fatalf("no ring icon: %v", h)
	}
	panel.Clear()
	if handlers[h] != nil || len(handlers) != before {
		t.Errorf("%d windows are left, %d before", len(handlers), before)
	}
}
