package gui

import (
	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

// Sizes of the storage bar and its legend, in DIPs.
const (
	barHeight = 8
	// minSegmentWidth keeps a small segment visible.
	minSegmentWidth = 4
	swatchSize      = 10
	swatchGap       = 6  // between a swatch and its name
	legendSizeGap   = 2  // between a name and its size
	legendGap       = 24 // between two entries
)

// storageBar adds the bar of the used space and its legend (GUI spec OV-4).
func (c *card) storageBar(segments []view.Segment, name string) {
	pal := c.t.Palette
	if bar, err := widget.NewBar(c.t, c.panel.HWND(), pal.Surface, pal.SurfaceAlt); err == nil {
		c.panel.Adopt(bar.HWND())
		var parts []widget.Segment
		for i, f := range barFractions(segments, c.t.Scale.Px(minSegmentWidth), c.width) {
			if k := segments[i].Kind; k != view.SegmentFree {
				parts = append(parts, widget.Segment{Fraction: f, Color: segmentColor(pal, k)})
			}
		}
		bar.Set(parts, name)
		c.row(barHeight, cell{hwnd: bar.HWND(), fill: true})
	}
	var legend []cell
	for _, s := range segments {
		legend = append(legend, c.legendEntry(s))
	}
	c.row(cardRowHeight, legend...)
}

// barFractions returns the shares of the segments in a bar width pixels
// wide. One that is not empty gets at least least pixels, which the largest
// segment gives up.
func barFractions(segments []view.Segment, least, width int32) []float64 {
	fractions := make([]float64, len(segments))
	largest := 0
	for i, s := range segments {
		fractions[i] = s.Fraction
		if s.Fraction > segments[largest].Fraction {
			largest = i
		}
	}
	if width <= least*int32(len(segments)) {
		return fractions // not laid out yet
	}
	smallest := float64(least) / float64(width)
	for i, f := range fractions {
		if f > 0 && f < smallest {
			fractions[i] = smallest
			fractions[largest] -= smallest - f
		}
	}
	return fractions
}

// legendEntry returns the cell of a segment in the legend: a square in its
// color, its name and its size. The tooltip has the exact size.
func (c *card) legendEntry(s view.Segment) cell {
	pal, sc := c.t.Palette, c.t.Scale
	swatch := c.swatch(s.Kind)
	name := c.tip(c.label(s.Name, widget.TextCaption, pal.TextSecondary), s.Tip)
	size := c.tip(c.label(s.Size, widget.TextCaption, pal.Text), s.Tip)
	nameLeft := sc.Px(swatchSize + swatchGap)
	sizeLeft := nameLeft + measure(c.t, s.Name, widget.TextCaption) + sc.Px(legendSizeGap)
	width := sizeLeft + measure(c.t, s.Size, widget.TextCaption)
	_, line := c.t.Fonts.Measure(s.Name, widget.TextCaption)
	return cell{px: width + sc.Px(legendGap-cellGap), place: func(r win32.Rect) {
		// The labels start at the row's top: the swatch is centered on
		// their line, not on the row.
		side := sc.Px(swatchSize)
		top := r.Top + (line-side+1)/2
		swatch(win32.Rect{Left: r.Left, Top: top, Right: r.Left + side, Bottom: top + side})
		win32.SetWindowPos(name, win32.Rect{Left: r.Left + nameLeft, Top: r.Top, Right: r.Left + sizeLeft, Bottom: r.Bottom})
		win32.SetWindowPos(size, win32.Rect{Left: r.Left + sizeLeft, Top: r.Top, Right: r.Left + width, Bottom: r.Bottom})
	}}
}

// swatch creates a square in the color of a segment and returns the function
// that places it. The free space, nearly as light as the card, gets an
// outline.
func (c *card) swatch(k view.SegmentKind) func(win32.Rect) {
	color := segmentColor(c.t.Palette, k)
	edge := color
	if k == view.SegmentFree {
		edge = c.t.Palette.Lines
	}
	outer, err := widget.NewPanel(c.t, c.panel.HWND(), 0, widget.PanelStyle{Back: edge})
	if err != nil {
		return func(win32.Rect) {}
	}
	c.panel.Adopt(outer.HWND())
	inner, err := widget.NewPanel(c.t, outer.HWND(), 0, widget.PanelStyle{Back: color})
	if err != nil {
		return func(r win32.Rect) { win32.SetWindowPos(outer.HWND(), r) }
	}
	return func(r win32.Rect) {
		win32.SetWindowPos(outer.HWND(), r)
		line := c.t.Scale.Px(1)
		win32.SetWindowPos(inner.HWND(), win32.Rect{Left: line, Top: line, Right: r.Width() - line, Bottom: r.Height() - line})
	}
}
