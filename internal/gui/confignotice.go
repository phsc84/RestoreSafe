package gui

import (
	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

const configNoticeClass = "RestoreSafeConfigNotice"

// Control IDs of the choices in the window about an out-of-date
// configuration file.
const (
	idNoticeUpdate = 831 + iota
	idNoticeEdit
	idNoticeLater
	idNoticeKeep
)

// Sizes of that window, in DIPs.
const (
	noticeWidth  = 560
	noticeMargin = 20
	// noticeCard is the height of a choice: its name and one line about it.
	noticeCard = 60
	// The explanations scroll when they are higher than noticeHintsMax, or
	// than what a low screen leaves, but at least noticeHintsMin.
	noticeHintsMax = 420
	noticeHintsMin = 120
)

// glyphs of the choices, and of a recommended value that has changed.
var (
	glyphUp    = widget.Glyph{Code: 0xE74A, Fallback: "↑"}
	glyphEdit  = widget.Glyph{Code: 0xE70F, Fallback: "✎"}
	glyphLater = widget.Glyph{Code: 0xE823, Fallback: "◷"}
	glyphKeep  = widget.Glyph{Code: 0xE718, Fallback: "✓"} // a pin
)

// noticeChoices are the control and the glyph of each choice.
var noticeChoices = map[view.ChoiceKind]struct {
	id    uintptr
	glyph widget.Glyph
}{
	view.ChoiceUpdate: {idNoticeUpdate, widget.GlyphRefresh},
	view.ChoiceKeep:   {idNoticeKeep, glyphKeep},
	view.ChoiceEdit:   {idNoticeEdit, glyphEdit},
	view.ChoiceLater:  {idNoticeLater, glyphLater},
}

// configNotice is the window that asks what to do about an out-of-date
// configuration file (GUI spec ST-10): what is out of date at the top, the
// choices below, modal to the main window.
type configNotice struct {
	win  *dialogWindow
	view *view.ConfigNotice
	// hints scrolls the explanations when there are many.
	hints     *widget.Panel
	hintStack *stack
	cards     []win32.HWND
	// choice is the ID of the chosen card, 0 while the window is open.
	choice uint16
}

// newConfigNotice creates the window for n, not shown yet.
func (a *app) newConfigNotice(n *view.ConfigNotice) (*configNotice, error) {
	win, err := newDialogWindow(a.theme, a.dialogOwner(), configNoticeClass, "RestoreSafe")
	if err != nil {
		return nil, err
	}
	d := &configNotice{win: win, view: n}
	d.hints, err = widget.NewPanel(win.theme, win.hwnd, 0, widget.PanelStyle{Back: win.theme.Palette.Surface})
	if err != nil {
		win.destroy()
		return nil, err
	}
	d.hints.OnScroll = d.placeHints
	win.onCommand = d.command
	// Enter takes the choice with the focus; Update without one.
	win.defID = func() uint16 { return idNoticeUpdate }
	win.onDpi = func(widget.Scale) { d.build(false) }
	d.build(true)
	return d, nil
}

// askConfigNotice shows n until the user has chosen, and returns the ID of
// the choice; closing the window is Not now.
func (a *app) askConfigNotice(n *view.ConfigNotice) uint16 {
	owner := a.dialogOwner()
	d, err := a.newConfigNotice(n)
	if err != nil {
		return idNoticeLater
	}
	win32.Enable(owner, false)
	win32.ShowWindow(d.win.hwnd, win32.SW_SHOWNORMAL)
	win32.SetFocus(d.cards[0])
	var msg win32.Msg
	for d.choice == 0 {
		more, err := win32.GetMessage(&msg)
		if err != nil || !more { // the program ends
			win32.PostQuitMessage(int32(msg.WParam))
			d.choice = idNoticeLater
			break
		}
		if !win32.IsDialogMessage(d.win.hwnd, &msg) {
			win32.TranslateAndDispatch(&msg)
		}
	}
	win32.Enable(owner, true)
	d.win.destroy()
	return d.choice
}

func (d *configNotice) command(id uint16) {
	switch id {
	case idNoticeUpdate, idNoticeKeep, idNoticeEdit, idNoticeLater:
		d.choice = id
	case win32.IDCANCEL:
		d.choice = idNoticeLater
	}
}

// build creates the controls and sizes the window to them; place centers it.
func (d *configNotice) build(place bool) {
	t := d.win.theme
	s, pal, panel := t.Scale, t.Palette, d.win.panel
	margin, width := s.Px(noticeMargin), s.Px(noticeWidth-2*noticeMargin)
	panel.Clear()

	head := newStack(t, panel, width)
	head.para(d.view.Title, widget.TextTitle, pal.Text, view.GlyphNone)
	head.place(margin, margin, width)

	choices := newStack(t, panel, width)
	choices.para(d.view.Question, widget.TextStrong, pal.Text, view.GlyphNone)
	choices.gap(8)
	d.cards = d.cards[:0]
	for i, c := range d.view.Choices {
		if i > 0 {
			choices.gap(8)
		}
		look := noticeChoices[c.Kind]
		h := panel.CardButton(look.glyph, c.Name, c.Text, look.id)
		d.cards = append(d.cards, h)
		choices.row(noticeCard, cell{hwnd: h, fill: true, height: noticeCard})
	}

	// The explanations get their height, up to a limit.
	d.fillHints(width)
	above, below := margin+head.height(), s.Px(noticeMargin)+choices.height()+margin
	most := s.Px(noticeHintsMax)
	if work, _, ok := win32.MonitorOf(win32.WindowRect(d.win.owner)); ok {
		most = max(min(most, work.Height()-s.Px(96)-above-below), s.Px(noticeHintsMin))
	}
	room := d.hintStack.height()
	if room > most {
		room = most
		d.fillHints(width - win32.SystemMetric(win32.SM_CXVSCROLL, uint32(s)))
	}
	d.win.resize(s.Px(noticeWidth), above+room+below, place)
	d.win.keepOnScreen()
	win32.SetWindowPos(d.hints.HWND(), win32.Rect{Left: margin, Top: above, Right: margin + width, Bottom: above + room})
	d.placeHints()
	choices.place(margin, above+room+s.Px(noticeMargin), width)
}

// fillHints builds the explanations for width pixels.
func (d *configNotice) fillHints(width int32) {
	d.hints.Clear()
	d.hintStack = newStack(d.win.theme, d.hints, width)
	addHints(d.hintStack, d.view.Hints)
}

func (d *configNotice) placeHints() { placeScrolled(d.hints, d.hintStack) }

// placeScrolled places st in its panel, which scrolls when st is higher.
func placeScrolled(panel *widget.Panel, st *stack) {
	panel.SetScroll(st.height())
	st.place(0, -panel.ScrollOffset(), st.width)
}

// addHints adds what is out of date in the configuration file: each kind
// under a heading with an icon, its settings indented below.
func addHints(st *stack, sections []view.HintSection) {
	pal := st.t.Palette
	indent := func(text string, style widget.TextStyle, color widget.Color) {
		st.row(stackLineHeight, cell{dip: iconWidth - cellGap}, st.text(text, style, color))
	}
	for _, section := range sections {
		st.gap(18)
		heading := st.text(section.Heading, widget.TextStrong, pal.Text)
		heading.icon = st.icon(section.Glyph, toneColor(pal, section.Tone))
		st.row(stackLineHeight, heading)
		for _, h := range section.Hints {
			st.gap(8)
			indent(h.Setting, widget.TextBody, pal.Text)
			indent(h.Text, widget.TextSmall, pal.TextSecondary)
		}
	}
}
