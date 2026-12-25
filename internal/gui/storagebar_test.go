package gui

import (
	"math"
	"testing"

	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

// GUI spec OV-4: a small segment stays visible, an empty one takes no room,
// and the bar stays as long as it is.
func TestBarFractionsKeepSmallSegmentsVisible(t *testing.T) {
	for _, tc := range []struct {
		name  string
		in    [3]float64
		width int32
		want  [3]float64
	}{
		{"all large", [3]float64{0.25, 0.25, 0.5}, 400, [3]float64{0.25, 0.25, 0.5}},
		{"exactly the least", [3]float64{0.01, 0.29, 0.7}, 400, [3]float64{0.01, 0.29, 0.7}},
		{"small backups", [3]float64{0.001, 0.299, 0.7}, 400, [3]float64{0.01, 0.299, 0.691}},
		{"a full drive of backups", [3]float64{0.998, 0.002, 0}, 400, [3]float64{0.99, 0.01, 0}},
		{"no backups", [3]float64{0, 0.5, 0.5}, 400, [3]float64{0, 0.5, 0.5}},
		{"before the first layout", [3]float64{0.001, 0.299, 0.7}, 0, [3]float64{0.001, 0.299, 0.7}},
		{"no room for all", [3]float64{0.001, 0.299, 0.7}, 12, [3]float64{0.001, 0.299, 0.7}},
	} {
		segments := []view.Segment{{Fraction: tc.in[0]}, {Fraction: tc.in[1]}, {Fraction: tc.in[2]}}
		for i, got := range barFractions(segments, 4, tc.width) {
			if math.Abs(got-tc.want[i]) > 1e-9 {
				t.Errorf("%s: segment %d gets %v, want %v", tc.name, i, got, tc.want[i])
			}
		}
	}
}

// GUI spec OV-4: the entries of the legend follow each other from the left,
// each in the color of its segment, and fit the narrowest window.
func TestLegendFitsTheNarrowestWindow(t *testing.T) {
	theme, win := testTheme(t)
	c, err := newCard(theme, win, nil)
	if err != nil {
		t.Fatal(err)
	}
	left := int32(0)
	for _, s := range []view.Segment{
		{Kind: view.SegmentBackups, Name: "Backups", Size: "888.8 GB"},
		{Kind: view.SegmentOther, Name: "Other", Size: "888.8 GB"},
		{Kind: view.SegmentFree, Name: "Free", Size: "888.8 GB"},
	} {
		left += c.legendEntry(s).px + theme.Scale.Px(cellGap)
	}
	room := theme.Scale.Px(widget.WindowMinWidth - widget.SidebarWidth - 4*widget.ContentPaddingX - 2*widget.CardPadding)
	if left > room {
		t.Fatalf("the legend needs %d px, the narrowest card has %d", left, room)
	}
	pal := theme.Palette
	if segmentColor(pal, view.SegmentBackups) != pal.BarBackups || segmentColor(pal, view.SegmentOther) != pal.BarOther || segmentColor(pal, view.SegmentFree) != pal.SurfaceAlt {
		t.Fatal("a swatch has another color than its segment of the bar")
	}
	win32.DestroyWindow(c.panel.HWND())
}
