package gui

import (
	"github.com/phsc84/restoresafe/internal/config"
	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

const configEditorClass = "RestoreSafeConfigEditor"

// Sizes of the configuration editor, in DIPs.
const (
	configEditorWidth     = 820
	configEditorHeight    = 620
	configEditorMinWidth  = 560
	configEditorMinHeight = 360
	configEditorMargin    = planMargin
	// configEditorMessage is the room for the message: two lines. It is
	// always there, so nothing moves; a longer message scrolls.
	configEditorMessage = 2 * stackLineHeight
	// configEditorHints is the room beside the text for the explanations of a
	// file that is out of date, with the margin at its right.
	configEditorHints = 340
)

// Control IDs of the configuration editor.
const (
	idEditorSave = 820 + iota
	idEditorClose
	idEditorCheck
)

// configEditor is the window that edits the configuration file (GUI spec
// 10.3), modal to the main window, with a message loop of its own.
type configEditor struct {
	a    *app
	win  *dialogWindow
	edit *widget.TextEditor
	// read is the text of the file as it was opened, or saved last.
	read string
	// message is the line under the text; msgPanel and msgStack show it.
	message  *view.EditorMessage
	msgPanel *widget.Panel
	msgStack *stack
	// hintPanel and hintStack show what is out of date in the file, beside
	// its text; nil when nothing was when the window opened.
	hintPanel *widget.Panel
	hintStack *stack

	save, close, check win32.HWND
	// saving is set while a worker writes the file, thenClose when the
	// window closes after that; ended once the window is to close.
	saving, thenClose, ended bool
	// ask asks what to do with changes when the window closes; tests replace it.
	ask func(view.Unsaved) unsavedAnswer
}

// unsavedAnswer is what the user wants to do with unsaved changes.
type unsavedAnswer int

const (
	keepEditing unsavedAnswer = iota
	saveFirst
	dontSave
)

// askUnsaved asks q; saving is the default.
func (e *configEditor) askUnsaved(q view.Unsaved) unsavedAnswer {
	const save, dont = 101, 102
	button, _ := e.a.taskDialog(e.win.hwnd, win32.TaskDialog{
		Instruction: q.Instruction,
		Content:     q.Content,
		Icon:        win32.TD_WARNING_ICON,
		Buttons:     []win32.TaskButton{{ID: save, Text: q.Save}, {ID: dont, Text: q.DontSave}, {ID: win32.IDCANCEL, Text: q.Cancel}},
		Default:     save,
	})
	switch button {
	case save:
		return saveFirst
	case dont:
		return dontSave
	}
	return keepEditing
}

// editConfig opens the configuration file for editing. The file is read on a
// worker goroutine: it can be on an unreachable network drive.
func (a *app) editConfig() {
	if a.editor != nil || a.openingEditor || a.starting {
		return
	}
	a.openingEditor = true
	path := a.opts.ConfigPath
	a.work(func() func() {
		text, err := config.ReadText(path)
		return func() {
			a.openingEditor = false
			switch {
			case a.starting, !win32.IsEnabled(a.hwnd): // another window opens, or is open
			case err != nil:
				if a.confirm(a.hwnd, view.ConfigNotEditable(path, err)) {
					a.open(path, true)
				}
			default:
				a.runConfigEditor(text)
			}
		}
	})
}

// runConfigEditor shows the editor with text until the user closes it.
func (a *app) runConfigEditor(text string) {
	e, err := a.newConfigEditor(text)
	if err != nil {
		a.open(a.opts.ConfigPath, true)
		return
	}
	a.editor = e
	win32.Enable(a.hwnd, false)
	win32.ShowWindow(e.win.hwnd, win32.SW_SHOWNORMAL)
	win32.SetFocus(e.edit.Field())
	var msg win32.Msg
	for !e.ended {
		more, err := win32.GetMessage(&msg)
		if err != nil || !more {
			win32.PostQuitMessage(int32(msg.WParam))
			break
		}
		if msg.Message == win32.WM_KEYDOWN && win32.TopWindow(msg.Hwnd) == e.win.hwnd && e.key(msg.WParam) {
			continue
		}
		if !win32.IsDialogMessage(e.win.hwnd, &msg) {
			win32.TranslateAndDispatch(&msg)
		}
	}
	a.editor = nil
	win32.Enable(a.hwnd, true)
	e.win.destroy()
	a.followConfig()
	a.offerPostponedUpdate()
}

// newConfigEditor creates the window, not shown yet.
func (a *app) newConfigEditor(text string) (*configEditor, error) {
	v := view.ConfigEditorOf(a.opts.ConfigPath)
	win, err := newDialogWindow(a.theme, a.hwnd, configEditorClass, v.Title)
	if err != nil {
		return nil, err
	}
	win32.SetStyle(win.hwnd, win32.Style(win.hwnd)|win32.WS_THICKFRAME)
	e := &configEditor{a: a, win: win, read: text}
	t, back := win.theme, win.theme.Palette.Surface
	e.edit, err = widget.NewTextEditor(t, win.panel.HWND(), widget.EditorOptions{Name: v.Name, Above: v.Above, Limit: config.MaxEditSize, Back: back, Syntax: widget.SyntaxYAML})
	if err == nil {
		e.msgPanel, err = widget.NewPanel(t, win.panel.HWND(), 0, widget.PanelStyle{Back: back})
	}
	if err == nil && e.notice() != nil {
		e.hintPanel, err = widget.NewPanel(t, win.panel.HWND(), 0, widget.PanelStyle{Back: back})
	}
	if err != nil {
		win.destroy()
		return nil, err
	}
	if e.hintPanel != nil {
		e.hintPanel.OnScroll = e.placeHints
	}
	e.edit.SetText(text)
	e.msgPanel.OnScroll = e.placeMessage
	e.edit.OnEdit = func() {
		if e.message != nil && e.message.Tone != view.ToneError { // "Saved" isn't true any more
			e.message = nil
			e.showMessage()
		}
	}
	e.ask = e.askUnsaved
	e.check = win.panel.Button(v.Check, idEditorCheck)
	e.save = win.panel.PrimaryButton(v.Save, idEditorSave)
	e.close = win.panel.Button(v.Close, idEditorClose)
	win.onCommand = e.command
	win.onMessage = e.windowMessage
	win.onDpi = func(widget.Scale) {
		e.edit.Restyle()
		e.showHints()
		e.showMessage()
	}
	e.showHints()
	e.open()
	e.showMessage()
	return e, nil
}

// open gives the window its first size and place, within the work area of
// the main window's monitor.
func (e *configEditor) open() {
	s := e.win.theme.Scale
	width := s.Px(configEditorWidth) + e.hintsWidth()
	work, _, ok := win32.MonitorOf(win32.WindowRect(e.win.owner))
	if ok {
		width = max(min(width, work.Width()-s.Px(2*configEditorMargin)), s.Px(configEditorMinWidth)+e.hintsWidth())
	}
	e.win.resize(width, s.Px(configEditorHeight), true)
	if r := win32.WindowRect(e.win.hwnd); ok {
		x := max(min(r.Left, work.Right-r.Width()), work.Left)
		win32.SetWindowPos(e.win.hwnd, win32.Rect{Left: x, Top: r.Top, Right: x + r.Width(), Bottom: r.Bottom})
	}
}

// notice says what is out of date in the file as it was read last, nil when
// nothing is.
func (e *configEditor) notice() *view.ConfigNotice {
	return view.ConfigNoticeOf(e.a.opts.Config, e.a.opts.ConfigPath)
}

// hintsWidth is the room of the explanations in pixels, 0 without them.
func (e *configEditor) hintsWidth() int32 {
	if e.hintPanel == nil {
		return 0
	}
	return e.win.theme.Scale.Px(configEditorHints)
}

// showHints explains beside the text what is out of date in the file (GUI
// spec ST-17). The room stays when nothing is any more, so nothing moves.
func (e *configEditor) showHints() {
	if e.hintPanel == nil {
		return
	}
	t := e.win.theme
	pal := t.Palette
	v := view.ConfigEditorOf(e.a.opts.ConfigPath)
	e.hintPanel.Clear()
	width := e.hintsWidth() - t.Scale.Px(configEditorMargin) - win32.SystemMetric(win32.SM_CXVSCROLL, uint32(t.Scale))
	st := newStack(t, e.hintPanel, width)
	st.para(v.HintsTitle, widget.TextStrong, pal.Text, view.GlyphNone)
	if n := e.notice(); n != nil {
		for _, section := range n.Hints {
			st.gap(12)
			st.para(section.Heading, widget.TextSmall, pal.TextSecondary, view.GlyphNone)
			for _, h := range section.Hints {
				st.gap(6)
				st.para(h.Setting, widget.TextBody, pal.Text, view.GlyphNone)
				st.para(h.Text, widget.TextSmall, pal.TextSecondary, view.GlyphNone)
			}
		}
	} else {
		st.gap(12)
		st.para(v.HintsNone, widget.TextBody, pal.Success, view.GlyphCheck)
	}
	e.hintStack = st
	e.placeHints()
}

// placeHints places the explanations in their panel, which scrolls when they
// are longer.
func (e *configEditor) placeHints() {
	e.hintPanel.SetScroll(e.hintStack.height())
	e.hintStack.place(0, -e.hintPanel.ScrollOffset(), e.hintStack.width)
}

// say shows m under the text.
func (e *configEditor) say(m view.EditorMessage) {
	e.message = &m
	e.showMessage()
}

// showMessage builds the line under the text for the width of the window.
func (e *configEditor) showMessage() {
	t := e.win.theme
	build := func(width int32) {
		e.msgPanel.Clear()
		e.msgStack = newStack(t, e.msgPanel, width)
		if m := e.message; m != nil {
			e.msgStack.para(m.Text, widget.TextBody, toneColor(t.Palette, m.Tone), m.Glyph)
		}
	}
	width := win32.ClientRect(e.win.hwnd).Width() - 2*t.Scale.Px(configEditorMargin)
	if build(width); e.msgStack.height() > t.Scale.Px(configEditorMessage) {
		build(width - win32.SystemMetric(win32.SM_CXVSCROLL, uint32(t.Scale)))
	}
	e.msgPanel.ScrollTo(0)
	e.layout()
}

// placeMessage places the message in its panel, which scrolls when the
// message is longer.
func (e *configEditor) placeMessage() {
	e.msgPanel.SetScroll(e.msgStack.height())
	e.msgStack.place(0, -e.msgPanel.ScrollOffset(), e.msgStack.width)
}

// layout places the controls: the text gets what the others leave.
func (e *configEditor) layout() {
	t := e.win.theme
	s := t.Scale
	area := widget.NewArea(s, win32.ClientRect(e.win.panel.HWND()))
	area.Bottom(configEditorMargin)
	row := widget.NewArea(s, area.Bottom(widget.ButtonHeight))
	row.Inset(configEditorMargin, 0, configEditorMargin, 0)
	for _, h := range []win32.HWND{e.close, e.save, e.check} {
		win32.SetWindowPos(h, row.RightPx(buttonWidth(t, h)))
		row.Right(8)
	}
	area.Bottom(12)
	msg := area.Bottom(configEditorMessage)
	area.Bottom(8)
	msg.Left += s.Px(configEditorMargin)
	msg.Right -= s.Px(configEditorMargin)
	win32.SetWindowPos(e.msgPanel.HWND(), msg)
	e.placeMessage()
	if e.hintPanel != nil {
		side := widget.NewArea(s, area.RightPx(e.hintsWidth()))
		side.Inset(0, configEditorMargin, configEditorMargin, 0)
		win32.SetWindowPos(e.hintPanel.HWND(), side.Rest())
		e.placeHints()
	}
	area.Top(configEditorMargin - 4) // the editor has 4 of its own
	e.edit.Place(area.Rest(), s.Px(configEditorMargin))
}

// windowMessage handles the messages about the size of the window.
func (e *configEditor) windowMessage(msg uint32, _, lparam uintptr) (uintptr, bool) {
	switch msg {
	case win32.WM_SIZE:
		win32.SetWindowPos(e.win.panel.HWND(), win32.ClientRect(e.win.hwnd))
		if e.msgStack != nil {
			e.showMessage() // it wraps to the new width
		}
		return 0, true
	case win32.WM_GETMINMAXINFO:
		s := widget.Scale(win32.DpiForWindow(e.win.hwnd))
		r := win32.WindowRectForClient(win32.Rect{Right: s.Px(configEditorMinWidth) + e.hintsWidth(), Bottom: s.Px(configEditorMinHeight)}, win32.Style(e.win.hwnd), dialogExStyle, uint32(s))
		win32.MinMaxInfoParam(lparam).MinTrackSize = win32.Point{X: r.Width(), Y: r.Height()}
		return 0, true
	}
	return 0, false
}

// key handles the keys of the editor before the dialog manager sees them.
func (e *configEditor) key(vk uintptr) bool {
	alt := win32.KeyDown(win32.VK_MENU) // AltGr is Ctrl+Alt
	switch {
	case e.edit.Key(vk):
	case vk == 'S' && win32.KeyDown(win32.VK_CONTROL) && !alt:
		e.command(idEditorSave)
	case vk == win32.VK_ESCAPE && !alt: // the text would keep it
		e.command(win32.IDCANCEL)
	default:
		return false
	}
	return true
}

// command handles the buttons, Esc and the close button of the window. Save
// keeps the window open.
func (e *configEditor) command(id uint16) {
	if e.saving || !win32.IsEnabled(e.win.hwnd) { // disabled: it asks a question
		return
	}
	switch id {
	case idEditorSave:
		e.saveText(false)
	case idEditorCheck:
		text := e.edit.Text()
		if err := config.CheckText(text); err != nil {
			e.failed(text, err)
			return
		}
		e.say(view.ConfigCorrect())
	case idEditorClose, win32.IDCANCEL:
		if !e.edit.Changed() {
			e.ended = true
			return
		}
		switch e.ask(view.UnsavedChanges(e.a.opts.ConfigPath)) {
		case saveFirst:
			e.saveText(true)
		case dontSave:
			e.ended = true
		}
	}
}

// failed shows err and selects the line of text it is about.
func (e *configEditor) failed(text string, err error) {
	e.say(view.ConfigNotSaved(err))
	if line := config.LineOf(text, err); line > 0 {
		e.edit.GoTo(line)
	}
}

// saveText writes the file on a worker goroutine, and then closes the window
// if thenClose is set. A text that doesn't load, or a file that can't be
// written, keeps it open.
func (e *configEditor) saveText(thenClose bool) {
	text, path := e.edit.Text(), e.a.opts.ConfigPath
	e.thenClose = thenClose
	e.setSaving(true)
	e.a.work(func() func() {
		err := config.SaveText(path, e.read, text)
		return func() {
			if e.a.editor != e {
				return
			}
			e.setSaving(false)
			if err != nil {
				e.failed(text, err)
				return
			}
			changed := text != e.read
			e.read = text
			e.edit.Saved(text)
			if e.ended = e.thenClose; e.ended {
				return // what follows the window reads the file again
			}
			e.say(view.ConfigSaved(changed, e.a.run != nil))
			e.a.followConfig()
		}
	})
}

func (e *configEditor) setSaving(on bool) {
	e.saving = on
	e.edit.SetReadOnly(on)
}

// work runs do on a worker goroutine, and what do returns on the window's
// thread afterwards.
func (a *app) work(do func() (then func())) {
	go func() {
		then := do()
		a.mu.Lock()
		a.pendingWork = append(a.pendingWork, then)
		a.mu.Unlock()
		win32.PostMessage(a.hwnd, msgWorked, 0, 0) //nolint:errcheck
	}()
}

// worked goes on with what work has finished.
func (a *app) worked() {
	a.mu.Lock()
	done := a.pendingWork
	a.pendingWork = nil
	a.mu.Unlock()
	for _, then := range done {
		then()
	}
}
