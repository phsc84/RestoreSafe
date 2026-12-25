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
)

// Control IDs of the configuration editor.
const (
	idEditorSave = 820 + iota
	idEditorCancel
	idEditorCheck
	idEditorOpen
)

// configEditor is the window that edits the configuration file (GUI spec
// 10.3), modal to the main window, with a message loop of its own.
type configEditor struct {
	a    *app
	win  *dialogWindow
	edit *widget.TextEditor
	// read is the text of the file as it was opened.
	read string
	// message is the line under the text; msgPanel and msgStack show it.
	message  *view.EditorMessage
	msgPanel *widget.Panel
	msgStack *stack

	save, cancel, check, other win32.HWND
	// saving is set while a worker writes the file; ended once the window
	// is to close, thenOpen when another program is to open the file then.
	saving, ended, thenOpen bool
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
	if e.thenOpen {
		a.open(a.opts.ConfigPath, true)
	}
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
	if err != nil {
		win.destroy()
		return nil, err
	}
	e.edit.SetText(text)
	e.edit.OnNotFound = func(what string) { e.say(view.NotInText(what)) }
	e.other = win.panel.Button(v.Open, idEditorOpen)
	e.check = win.panel.Button(v.Check, idEditorCheck)
	e.save = win.panel.PrimaryButton(v.Save, idEditorSave)
	e.cancel = win.panel.Button(v.Cancel, idEditorCancel)
	win.onCommand = e.command
	win.onMessage = e.windowMessage
	win.onDpi = func(widget.Scale) {
		e.edit.Restyle()
		e.showMessage()
	}
	s := t.Scale
	win.resize(s.Px(configEditorWidth), s.Px(configEditorHeight), true)
	e.showMessage()
	return e, nil
}

// say shows m under the text.
func (e *configEditor) say(m view.EditorMessage) {
	e.message = &m
	e.showMessage()
}

// showMessage builds the line under the text for the width of the window.
func (e *configEditor) showMessage() {
	t := e.win.theme
	e.msgPanel.Clear()
	e.msgStack = newStack(t, e.msgPanel, win32.ClientRect(e.win.hwnd).Width()-2*t.Scale.Px(configEditorMargin))
	if m := e.message; m != nil {
		e.msgStack.gap(8)
		e.msgStack.para(m.Text, widget.TextBody, toneColor(t.Palette, m.Tone), m.Glyph)
	}
	e.layout()
}

// layout places the controls: the text gives way to the line under it.
func (e *configEditor) layout() {
	t := e.win.theme
	s := t.Scale
	area := widget.NewArea(s, win32.ClientRect(e.win.panel.HWND()))
	area.Bottom(configEditorMargin)
	row := widget.NewArea(s, area.Bottom(widget.ButtonHeight))
	row.Inset(configEditorMargin, 0, configEditorMargin, 0)
	open := row.R
	open.Right = open.Left + buttonWidth(t, e.other)
	win32.SetWindowPos(e.other, open)
	for _, h := range []win32.HWND{e.cancel, e.save, e.check} {
		win32.SetWindowPos(h, row.RightPx(buttonWidth(t, h)))
		row.Right(8)
	}
	area.Bottom(12)
	msg := area.BottomPx(e.msgStack.height())
	msg.Left += s.Px(configEditorMargin)
	msg.Right -= s.Px(configEditorMargin)
	win32.SetWindowPos(e.msgPanel.HWND(), msg)
	e.msgStack.place(0, 0, e.msgStack.width)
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
		r := win32.WindowRectForClient(win32.Rect{Right: s.Px(configEditorMinWidth), Bottom: s.Px(configEditorMinHeight)}, win32.Style(e.win.hwnd), dialogExStyle, uint32(s))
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

// command handles the buttons, Esc and the close button of the window.
func (e *configEditor) command(id uint16) {
	if e.saving || !win32.IsEnabled(e.win.hwnd) { // disabled: it asks a question
		return
	}
	switch id {
	case idEditorSave:
		e.saveText()
	case idEditorCheck:
		text := e.edit.Text()
		if err := config.CheckText(text); err != nil {
			e.failed(text, err)
			return
		}
		e.say(view.ConfigCorrect())
	case idEditorOpen, idEditorCancel, win32.IDCANCEL:
		if !e.edit.Changed() || e.a.confirm(e.win.hwnd, view.DiscardChanges()) {
			e.ended, e.thenOpen = true, id == idEditorOpen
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

// saveText writes the file on a worker goroutine and closes the window; a
// text that doesn't load, or a file that can't be written, keeps it open.
func (e *configEditor) saveText() {
	text, path := e.edit.Text(), e.a.opts.ConfigPath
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
			e.ended = true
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
