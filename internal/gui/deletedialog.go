package gui

import (
	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/gui/widget"
	"github.com/phsc84/restoresafe/internal/gui/win32"
)

// deleteClass is the window class of the Delete window; the GUI tests find
// it by it.
const deleteClass = "RestoreSafeDeleteDialog"

// Sizes of the Delete window, in DIPs.
const (
	deleteWidth      = 560
	deleteFieldWidth = 214
	deleteIndent     = 12
	deleteTypeWidth  = 64
	deleteDateWidth  = 72
	deleteSizeWidth  = 72
)

// Control IDs of the Delete window.
const (
	idDeleteConfirm = 490
	idDeleteCancel  = 491
	idDeleteWord    = 492
)

// deleteDialog is the open Delete window (GUI spec BK-10, figure 7.4).
type deleteDialog struct {
	win             *dialogWindow
	v               view.DeleteDialog
	st              *stack
	word            win32.HWND
	confirm, cancel win32.HWND
	open, confirmed bool
}

// confirmDelete shows the Delete window for v, modal to the main window,
// and reports whether the user typed the word and chose Delete.
func (a *app) confirmDelete(v view.DeleteDialog) bool {
	owner := a.hwnd
	win, err := newDialogWindow(a.theme, owner, deleteClass, view.DeleteTitle)
	if err != nil {
		return false
	}
	d := &deleteDialog{win: win, v: v, open: true}
	win.onCommand = d.command
	win.onEditChange = func(id uint16) {
		if id == idDeleteWord {
			win32.Enable(d.confirm, d.v.Matches(win32.Text(d.word)))
		}
	}
	// Enter doesn't press Delete (BK-10), and no other button is the
	// default: Enter in the field does nothing.
	win.defID = func() uint16 { return 0 }
	win.onDpi = func(widget.Scale) {
		d.win.panel.Clear()
		typed := win32.Text(d.word)
		d.build()
		win32.SetText(d.word, typed)
		d.layout(false)
	}
	d.build()
	d.layout(true)
	d.run(owner)
	win.destroy()
	return d.confirmed
}

// build creates the window's controls in the order they show.
func (d *deleteDialog) build() {
	v, t, panel := d.v, d.win.theme, d.win.panel
	s, pal := t.Scale, t.Palette
	st := newStack(t, panel, s.Px(deleteWidth-2*credentialMargin))
	d.st = st
	st.para(v.Heading, widget.TextStrong, pal.Text, view.GlyphNone)
	if v.Why != "" {
		st.gap(8)
		st.para(v.Why, widget.TextSmall, pal.Text, view.GlyphNone)
	}
	// One block per folder: its name on a line of its own, so that a long
	// name isn't cut, and its sets below it.
	for _, f := range v.Folders {
		st.gap(10)
		st.para(f.Name, widget.TextStrong, pal.Text, view.GlyphNone)
		for _, r := range f.Rows {
			st.row(stackLineHeight,
				cell{dip: deleteIndent},
				cell{hwnd: panel.Label(r.Badge.Text, widget.TextBody, pal.Text), dip: deleteTypeWidth},
				cell{hwnd: panel.Label(r.Date, widget.TextBody, pal.Text), dip: deleteDateWidth},
				cell{hwnd: panel.Label(r.Size, widget.TextBody, pal.Text), dip: deleteSizeWidth},
				cell{hwnd: panel.Label(r.Extra, widget.TextSmall, pal.TextSecondary), fill: true},
			)
		}
	}
	st.gap(10)
	st.para(v.Total, widget.TextStrong, pal.Text, view.GlyphNone)
	if v.Hidden != "" {
		st.gap(8)
		color := toneColor(pal, view.ToneWarning)
		st.para(v.Hidden, widget.TextSmall, color, view.GlyphWarning)
	}
	st.gap(10)
	st.para(v.Note, widget.TextSmall, pal.TextSecondary, view.GlyphNone)
	st.gap(12)
	st.row(fieldLabelHeight, cell{hwnd: panel.Label(v.Label, widget.TextSmall, pal.Text), fill: true})
	e, _ := win32.CreateWindow(0, "EDIT", "", win32.WS_CHILD|win32.WS_VISIBLE|win32.WS_TABSTOP|win32.WS_BORDER|win32.ES_AUTOHSCROLL, 0, 0, 0, 0, panel.HWND(), idDeleteWord)
	panel.Adopt(e)
	win32.SetFont(e, t.Fonts.Get(widget.TextBody))
	win32.SetAccessibleName(e, v.Label)
	d.word = e
	st.row(widget.EditHeight, cell{hwnd: e, dip: deleteFieldWidth})

	// Delete has the primary style, grey while disabled and blue once the
	// field matches, but isn't the default: Enter doesn't press it. Cancel
	// is the one Esc and the close button choose.
	d.confirm = panel.PrimaryButton(view.ButtonDeleteConfirm, idDeleteConfirm)
	win32.Enable(d.confirm, false)
	d.cancel = panel.Button(view.ButtonDeleteCancel, idDeleteCancel)
}

// layout sizes the window to its content, with Delete and Cancel at the
// bottom right; place centers it over the main window.
func (d *deleteDialog) layout(place bool) {
	t := d.win.theme
	s := t.Scale
	margin := s.Px(credentialMargin)
	buttonsH := s.Px(widget.ButtonHeight)
	w := s.Px(deleteWidth)
	h := margin + d.st.height() + 2*margin + buttonsH
	d.win.resize(w, h, place)
	d.st.place(margin, margin, d.st.width)
	row := widget.NewArea(s, win32.Rect{Left: margin, Top: h - margin - buttonsH, Right: w - margin, Bottom: h - margin})
	win32.SetWindowPos(d.cancel, row.RightPx(max(buttonWidth(t, d.cancel), s.Px(dialogButton))))
	row.Right(8)
	win32.SetWindowPos(d.confirm, row.RightPx(max(buttonWidth(t, d.confirm), s.Px(dialogButton))))
}

// command handles the buttons; Delete only while the field matches.
func (d *deleteDialog) command(id uint16) {
	switch id {
	case idDeleteConfirm:
		if d.v.Matches(win32.Text(d.word)) {
			d.confirmed, d.open = true, false
		}
	case idDeleteCancel, win32.IDCANCEL:
		d.open = false
	}
}

// run shows the window modal to owner and handles its messages until it
// closes. A WM_QUIT closes it and goes on to the main loop.
func (d *deleteDialog) run(owner win32.HWND) {
	win32.Enable(owner, false)
	win32.ShowWindow(d.win.hwnd, win32.SW_SHOWNORMAL)
	win32.SetFocus(d.word)
	var msg win32.Msg
	for d.open {
		more, err := win32.GetMessage(&msg)
		if err != nil || !more {
			win32.PostQuitMessage(int32(msg.WParam))
			d.confirmed, d.open = false, false
			break
		}
		if !win32.IsDialogMessage(d.win.hwnd, &msg) {
			win32.TranslateAndDispatch(&msg)
		}
	}
	win32.Enable(owner, true)
}
