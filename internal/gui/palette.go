package gui

import (
	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

// The colors and glyphs of the widgets for the tones, badges, segments and
// glyphs of package view.

// toneColor is the text color of a tone.
func toneColor(p widget.Palette, t view.Tone) widget.Color {
	switch t {
	case view.ToneSuccess:
		return p.Success
	case view.ToneWarning:
		return p.Warning
	case view.ToneError:
		return p.Error
	case view.ToneInfo:
		return p.AccentText
	case view.ToneSecondary:
		return p.TextSecondary
	}
	return p.Text
}

// heroColors are the colors of a hero's glyph and of the circle behind it.
func heroColors(p widget.Palette, t view.Tone) (fore, circle widget.Color) {
	switch t {
	case view.ToneSuccess:
		return p.Success, p.SuccessBack
	case view.ToneWarning:
		return p.Warning, p.WarningBack
	case view.ToneError:
		return p.Error, p.ErrorBack
	}
	return p.Neutral, p.NeutralBack
}

// badgeColors are the colors of a backup type badge (FULL, DIFF).
func badgeColors(p widget.Palette, k view.BadgeKind) (fore, back widget.Color) {
	if k == view.BadgeDiff {
		return p.Diff, p.DiffBack
	}
	return p.Full, p.FullBack
}

// segmentColor is the color of a segment of the storage bar and of its square
// in the legend.
func segmentColor(p widget.Palette, k view.SegmentKind) widget.Color {
	switch k {
	case view.SegmentBackups:
		return p.BarBackups
	case view.SegmentOther:
		return p.BarOther
	}
	return p.SurfaceAlt
}

// glyphOf is the widget glyph of a view glyph.
func glyphOf(g view.Glyph) widget.Glyph {
	switch g {
	case view.GlyphCheck:
		return widget.GlyphCheck
	case view.GlyphWarning:
		return widget.GlyphWarning
	case view.GlyphError:
		return widget.GlyphError
	case view.GlyphInfo:
		return widget.GlyphInfo
	case view.GlyphFolder:
		return widget.GlyphFolder
	case view.GlyphDrive:
		return widget.GlyphDrive
	case view.GlyphKey:
		return widget.GlyphKey
	case view.GlyphUp:
		return glyphUp
	}
	return widget.GlyphShield
}

// drawBadgeCell draws a type badge over the cell (item, col) of the list lv,
// on the background the list paints the row with, so the badge shows on a
// selected row too, as on the others.
func drawBadgeCell(hdc uintptr, t *widget.Theme, lv win32.HWND, item, col int, b view.Badge) {
	cell := win32.ListSubItemRect(lv, item, col)
	widget.FillRect(hdc, cell, rowBack(lv, item, t.Palette))
	fore, back := badgeColors(t.Palette, b.Kind)
	widget.DrawBadge(hdc, t, cell, b.Text, fore, back)
}

// pathCellPadding is the space left and right of a path in its cell, in
// DIPs.
const pathCellPadding = 4

// drawPathCell draws the path c over the cell (item, col) of the list lv,
// shortened to the column's width: the folder's name stands out from what
// comes before it. On a selected row with the focus both have the system's
// color for it.
func drawPathCell(hdc uintptr, t *widget.Theme, lv win32.HWND, item, col int, c view.TableCell) {
	cell := win32.ListSubItemRect(lv, item, col)
	// For the first column the list returns the whole row.
	cell.Right = cell.Left + win32.ListColumnWidth(lv, col)
	widget.FillRect(hdc, cell, rowBack(lv, item, t.Palette))
	parentColor, nameColor := t.Palette.TextSecondary, toneColor(t.Palette, c.Tone)
	if win32.ListSelected(lv) == item && win32.Focus() == lv {
		nameColor = widget.Color(win32.SysColor(win32.COLOR_HIGHLIGHTTEXT))
		parentColor = nameColor
	}
	pad := t.Scale.Px(pathCellPadding)
	cell.Left, cell.Right = cell.Left+pad, cell.Right-pad
	parent, name := view.FitPath(c.Text, cell.Width(), func(s string) int32 {
		w, _ := t.Fonts.Measure(s, widget.TextBody)
		return w
	})
	widget.DrawPath(hdc, t, cell, parent, name, parentColor, nameColor)
}

// rowBack returns the color a plain list view paints the row of item with:
// the system highlight while it is selected and the list has the focus; the
// face color while it is selected without, if the list shows its selection
// always; the surface otherwise.
func rowBack(lv win32.HWND, item int, p widget.Palette) widget.Color {
	switch {
	case win32.ListSelected(lv) != item:
		return p.Surface
	case win32.Focus() == lv:
		return widget.Color(win32.SysColor(win32.COLOR_HIGHLIGHT))
	case win32.Style(lv)&win32.LVS_SHOWSELALWAYS != 0:
		return widget.Color(win32.SysColor(win32.COLOR_BTNFACE))
	}
	return p.Surface
}
