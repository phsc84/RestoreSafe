package gui

import (
	"github.com/phsc84/restoresafe/internal/gui/flow"
	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

// shell is the new interface around the pages: the sidebar, the status bar
// and the pages (GUI spec 3.2).
type shell struct {
	sidebar  *widget.Sidebar
	status   *widget.Panel
	create   *createPage
	restore  *restorePage
	settings *settingsPage
	yubiKey  *yubiKeyPage
}

// sidebarGlyphs are the icons of the pages, in the order of view.Navigation.
var sidebarGlyphs = []widget.Glyph{widget.GlyphArchive, widget.GlyphHistory, widget.GlyphSettings, widget.GlyphKey}

func (a *app) createShell() error {
	t := a.theme
	var items []widget.SidebarItem
	for i, name := range view.Navigation() {
		items = append(items, widget.SidebarItem{Glyph: sidebarGlyphs[i], Text: name, Bottom: i == view.PageYubiKey})
	}
	sidebar, err := widget.NewSidebar(t, a.hwnd, idSidebar, widget.SidebarLayout{Row: 34, Glyph: 12, Text: 8}, items)
	if err != nil {
		return err
	}
	sidebar.OnSelect = func(page int) {
		if page != a.page { // choosing the shown page again does nothing
			a.showPage(page)
		}
	}
	a.shell.sidebar = sidebar

	status, err := widget.NewPanel(t, a.hwnd, idStatus, widget.PanelStyle{Back: t.Palette.SurfaceAlt})
	if err != nil {
		return err
	}
	a.shell.status = status

	if a.shell.create, err = newCreatePage(a); err != nil {
		return err
	}
	if a.shell.restore, err = newRestorePage(a); err != nil {
		return err
	}
	if a.shell.settings, err = newSettingsPage(a); err != nil {
		return err
	}
	if a.shell.yubiKey, err = newYubiKeyPage(a); err != nil {
		return err
	}
	a.refreshShell()
	return nil
}

// pagePanels returns the panels of the navigation's pages, in order.
func (a *app) pagePanels() []*widget.Panel {
	return []*widget.Panel{a.shell.create.panel, a.shell.restore.panel, a.shell.settings.panel, a.shell.yubiKey.panel}
}

// showPage shows a page of the navigation. The YubiKey page checks the
// YubiKey each time it is shown (GUI spec YK-3).
func (a *app) showPage(page int) {
	if page == view.PageYubiKey && !a.yubiKeyVisible() {
		return
	}
	a.page = page
	for i, p := range a.pagePanels() {
		p.Show(i == page)
	}
	a.shell.sidebar.Select(page)
	a.layout()
	if page == view.PageYubiKey {
		a.diagnoseYubiKey()
	}
}

// showYubiKeyItem shows the YubiKey item while YubiKeys are in use; when it
// goes while its page is shown, Settings takes its place (YK-1).
func (a *app) showYubiKeyItem() {
	visible := a.yubiKeyVisible()
	if !visible && a.page == view.PageYubiKey {
		a.showPage(view.PageSettings)
	}
	a.shell.sidebar.SetHidden(view.PageYubiKey, !visible)
}

// layoutShell places the sidebar, the status bar and the shown page.
func (a *app) layoutShell(client win32.Rect) {
	area := widget.NewArea(a.theme.Scale, client)
	win32.SetWindowPos(a.shell.status.HWND(), area.Bottom(widget.StatusBarHeight))
	win32.SetWindowPos(a.shell.sidebar.HWND(), area.Left(widget.SidebarWidth))
	content := area.Rest()
	for _, p := range a.pagePanels() {
		win32.SetWindowPos(p.HWND(), content)
	}
	a.shell.create.layout()
	a.shell.restore.layout()
	a.shell.settings.layout()
	a.shell.yubiKey.layout()
	for i, p := range a.pagePanels() {
		if i == a.page {
			win32.RedrawAll(p.HWND())
		}
	}
}

// atOnce keeps what the window shows in front of the user until the returned
// function is called: the steps in between, in which cards are made anew and
// move, would be seen as flicker (GUI spec OV-9). Calls may be nested.
// Nothing that waits for the user may run meanwhile.
func (a *app) atOnce() (done func()) {
	if a.cover != nil {
		return func() {}
	}
	a.cover = widget.NewCover(a.hwnd)
	return func() {
		a.cover.Lift()
		a.cover = nil
	}
}

// refreshShell shows the current snapshot on the pages and the status bar.
func (a *app) refreshShell() {
	if a.shell.create == nil || a.shellWaits() {
		return
	}
	defer a.atOnce()()
	a.shell.create.update()
	a.shell.restore.update()
	a.shell.settings.update()
	a.shell.yubiKey.update()
	a.showYubiKeyItem()
	a.layout()
}

// shellWaits reports whether the main window keeps what it shows because the
// Create backup window is open over it (GUI spec ST-2): a check or a plan
// made again would change the pages several times behind the plan. They are
// refreshed once when that window closes.
func (a *app) shellWaits() bool {
	if a.plan == nil {
		return false
	}
	a.shellStale = true
	return true
}

// restyleShell applies the theme's fonts after a DPI change.
func (a *app) restyleShell() {
	a.shell.status.Restyle()
	win32.Invalidate(a.shell.sidebar.HWND())
	a.shell.create.restyle()
	a.shell.restore.restyle()
	a.shell.restore.update()
	a.shell.settings.restyle()
	a.shell.yubiKey.restyle()
}

// do runs the action of a button or link.
func (a *app) do(action view.Action) {
	switch action {
	case view.ActionBackUp:
		if a.snapshot != nil && !a.snapshot.BlocksBackup {
			a.backUp()
		}
	case view.ActionRestore, view.ActionVerify, view.ActionDelete:
		a.doWithSelection(action)
	case view.ActionOpenRestored:
		if r := a.machine.Current(); r != nil && r.Restore != nil {
			a.open(r.Restore.Destination, false)
		}
	case view.ActionCheckAgain:
		a.reload() // re-reads config.yaml, then checks again
		if a.page == view.PageYubiKey {
			a.diagnoseYubiKey()
		}
	case view.ActionTestYubiKey, view.ActionOpenSignInSettings, view.ActionOpenWindowsUpdate, view.ActionOpenAuthenticator, view.ActionCopyDetails:
		a.doOnYubiKeyPage(action)
	case view.ActionShowInBackups:
		a.showPage(view.PageRestore)
	case view.ActionOpenSettings:
		a.showPage(view.PageSettings)
	case view.ActionEditConfig:
		a.editConfig()
	case view.ActionCancel:
		a.confirmCancel()
	case view.ActionShowLog:
		a.showRunLog()
	case view.ActionShowDetails:
		a.showResultDetails()
	case view.ActionDismiss:
		a.dismiss()
	case view.ActionOpenBackupDir:
		a.open(a.backupDir, false)
	}
}

// doOnYubiKeyPage runs an action that only the YubiKey page offers.
func (a *app) doOnYubiKeyPage(action view.Action) {
	switch action {
	case view.ActionTestYubiKey:
		a.testYubiKey()
	case view.ActionOpenSignInSettings:
		a.open(view.SignInSettingsURI, false)
	case view.ActionOpenWindowsUpdate:
		a.open(view.WindowsUpdateURI, false)
	case view.ActionOpenAuthenticator:
		a.openAuthenticator()
	case view.ActionCopyDetails:
		a.copyYubiKeyDetails()
	}
}

// doWithSelection runs an action on the backup selected on the Backups page.
// What is selected is read before the backups are checked again.
func (a *app) doWithSelection(action view.Action) {
	b := a.shell.restore
	bar, run, sets := b.bar, b.selRun, b.chosen()
	switch action {
	case view.ActionRestore:
		if len(sets) > 0 {
			a.withSameBackups(func() { a.openRestore(run, sets) })
		}
	case view.ActionVerify:
		if len(sets) > 0 {
			a.withSameBackups(func() {
				a.verifyWhat, a.verifyWhole, a.verifyHidden = bar.What, bar.Whole, bar.Hidden
				a.startOperation(opRequest{op: flow.OpVerify, sets: sets})
			})
		}
	case view.ActionDelete:
		if bar.Delete.Enabled {
			a.withSameBackups(func() { a.deleteBackup(bar) })
		}
	}
}

// backUp plans a backup with the configuration in the file. With a file that
// doesn't load, the hero says so and nothing starts.
func (a *app) backUp() {
	a.startWith(func(ok bool) {
		if ok {
			a.startOperation(opRequest{op: flow.OpBackup})
		}
	})
}

// planAgain plans the backup again in its open window, with the changed
// configuration. The window closes when the file doesn't load: the hero
// says so.
func (a *app) planAgain() {
	p := a.plan
	a.startWith(func(ok bool) {
		if a.plan != p {
			return // cancelled meanwhile
		}
		if ok {
			a.startOperation(opRequest{op: flow.OpBackup})
		}
		if a.run == nil {
			p.close()
			a.refreshRun()
			a.focusPage()
		}
	})
}

// startWith calls withCurrentConfig for a then that starts an operation. The
// offer to update the file waits for it.
func (a *app) startWith(then func(ok bool)) {
	a.starting = true
	a.withCurrentConfig(func(ok bool) {
		a.starting = false
		then(ok)
		a.offerPostponedUpdate()
	})
}

// withSameBackups calls then with the configuration in the file, for an
// operation on backups chosen in the list. A file that doesn't load doesn't
// stop it: the backups are still there. A file that names another backup
// directory does: the list is about to show other backups.
func (a *app) withSameBackups(then func()) {
	dir := a.backupDir
	a.startWith(func(bool) {
		if a.backupDir == dir {
			then()
		}
	})
}

// focusPage puts the keyboard focus on the shown page's first action.
func (a *app) focusPage() {
	if a.editor != nil {
		return // an operation that ends doesn't take the focus from it
	}
	switch a.page {
	case view.PageCreate:
		a.shell.create.focus()
	case view.PageRestore:
		a.shell.restore.focus()
	case view.PageYubiKey:
		a.shell.yubiKey.focus()
	default:
		win32.SetFocus(a.shell.sidebar.HWND())
	}
}

// actions maps the control IDs of a page's buttons and links to actions.
type actions map[uint16]view.Action

// button creates a button for b on p and records its action; primary makes
// it the accent-filled button.
func (m actions) button(p *widget.Panel, b view.Button, id uint16, primary bool) win32.HWND {
	var h win32.HWND
	if primary {
		h = p.PrimaryButton(b.Text, uintptr(id))
	} else {
		h = p.Button(b.Text, uintptr(id))
	}
	win32.Enable(h, b.Enabled)
	m[id] = b.Action
	return h
}

// link creates a link for b on p and records its action.
func (m actions) link(p *widget.Panel, b view.Button, id uint16) win32.HWND {
	h := p.Link(b.Text, uintptr(id))
	win32.Enable(h, b.Enabled)
	m[id] = b.Action
	return h
}

// paletteChanged follows Windows into or out of high contrast: the pages
// are built again in the new colors, and every open window gets its title bar.
func (a *app) paletteChanged() {
	p := widget.CurrentPalette()
	if p == a.theme.Palette || a.shell.sidebar == nil {
		return
	}
	a.theme.Palette = p
	for hwnd := range handlers {
		applyFrame(hwnd)
	}
	for _, h := range []win32.HWND{a.shell.sidebar.HWND(), a.shell.status.HWND(), a.shell.create.panel.HWND(), a.shell.restore.panel.HWND(), a.shell.settings.panel.HWND(), a.shell.yubiKey.panel.HWND()} {
		win32.DestroyWindow(h)
	}
	a.shell = shell{}
	if err := a.createShell(); err != nil {
		return
	}
	a.showPage(a.page)
	a.refreshShell()
	a.focusPage()
}
