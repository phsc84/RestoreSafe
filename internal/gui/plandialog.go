package gui

import (
	"time"

	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/gui/widget"
	"github.com/phsc84/restoresafe/internal/gui/win32"
	"github.com/phsc84/restoresafe/internal/workflow/interact"
)

// Control IDs of the Create backup window.
const (
	idPlanStart = 451 + iota
	idPlanFull
	idPlanNewKeys
	idPlanCancel
	idPlanDetails
	idPlanRemoves
)

const planClass = "RestoreSafePlan"

// planDialog is the Create backup window (GUI spec 6.1), a planWindow. It
// opens when the backup starts, with a marquee while the workflow measures
// the folders, shows each plan the workflow sends, and stays open while the
// user switches plans; its answers reach the workflow through answer.
type planDialog struct {
	*planWindow

	plan *interact.BackupPlan
	opts *interact.BackupStartOptions
	// answer answers ConfirmBackupStart; nil while no question is open.
	answer      func(interact.BackupStart, error)
	showRemoves bool
	// stale is set while the backup is planned again because config.yaml
	// changed: the window keeps the previous plan, with disabled buttons,
	// until the new one arrives.
	stale bool
	view  view.BackupPlanView
}

// openPlanDialog opens the Create backup window in its waiting state. One
// that is open waits for the new plan.
func (a *app) openPlanDialog() {
	if a.plan != nil {
		return
	}
	w, err := a.newPlanWindow(planClass, view.PlanTitle)
	if err != nil {
		return
	}
	p := &planDialog{planWindow: w}
	a.plan = p
	w.show(p.build, p.command, idPlanStart)
}

// setPlan shows a plan; the buttons wait for the question.
func (p *planDialog) setPlan(plan interact.BackupPlan) {
	p.plan, p.opts, p.stale, p.lockWait = &plan, nil, false, ""
	p.build(false)
}

// ask shows the choices and waits for the user.
func (p *planDialog) ask(opts interact.BackupStartOptions, answer func(interact.BackupStart, error)) {
	p.opts, p.answer = &opts, answer
	p.build(false)
	p.focus()
}

// build creates the controls for the current state and sizes the dialog.
func (p *planDialog) build(place bool) {
	st := p.begin(p.plan != nil)
	if p.plan == nil {
		p.view = view.BackupPlanView{Cancel: view.Button{Text: view.ButtonCancel, Action: view.ActionCancel, Enabled: true}}
		p.waiting(st)
	} else {
		p.view = view.BackupPlanOf(*p.plan, p.opts, p.a.opts.Config, time.Now())
		p.content(st)
	}

	// The buttons: the plan choices at the left, Start and Cancel at the
	// right.
	v := p.view
	var left, right []win32.HWND
	waiting := p.answer == nil
	if v.Full != nil {
		left = append(left, p.button(*v.Full, idPlanFull, false, waiting))
	}
	if v.NewKeys != nil {
		left = append(left, p.button(*v.NewKeys, idPlanNewKeys, false, waiting))
	}
	if v.Start != nil {
		p.start = p.button(*v.Start, idPlanStart, true, waiting)
		right = append(right, p.start)
	}
	right = append(right, p.button(v.Cancel, idPlanCancel, false, false))
	p.finish(left, right, place)
}

// content adds the plan: heading, folders, lines, issues.
func (p *planDialog) content(st *stack) {
	t := p.win.theme
	pal := t.Palette
	v := p.view
	panel := p.win.panel
	st.row(stackLineHeight, cell{hwnd: panel.PathLabel(v.Heading, widget.TextStrong, pal.Text), fill: true})
	note := v.KeysNote
	if p.stale {
		note = view.PlanAgainText(p.lockWait)
	}
	if note != "" {
		st.gap(4)
		st.para(note, widget.TextSmall, pal.AccentText, view.GlyphInfo)
	}
	st.gap(10)
	p.table.set(v.Table())
	p.table.add(st)
	for _, line := range []view.PlanLine{v.Space, v.Unlock, v.Afterwards} {
		color := pal.Text
		if line.Tone != view.ToneNeutral && line.Tone != view.ToneSuccess {
			color = toneColor(pal, line.Tone)
		}
		st.labeled(line.Label, line.Text, color, line.Glyph)
		st.gap(4)
	}
	if v.RemovesLink != "" {
		st.row(stackLineHeight, labelColumn(0), cell{hwnd: p.link(view.Button{Text: v.RemovesLink, Enabled: true}, idPlanRemoves), fill: true})
		if p.showRemoves {
			for _, r := range v.Removes {
				st.row(stackLineHeight, labelColumn(0), cell{hwnd: panel.Label(r, widget.TextSmall, pal.TextSecondary), fill: true})
			}
		}
	}
	if v.Note != "" {
		st.gap(8)
		st.para(v.Note, widget.TextSmall, pal.TextSecondary, view.GlyphInfo)
	}
	for _, issue := range v.Issues {
		st.gap(6)
		st.para(issue.Text, widget.TextBody, toneColor(pal, issue.Tone), issue.Glyph)
	}
	st.gap(8)
	st.row(stackLineHeight, cell{hwnd: p.link(v.Details, idPlanDetails), dip: 120})
}

func (p *planDialog) command(id uint16) {
	a := p.a
	switch id {
	case idPlanStart:
		if p.answer == nil {
			return
		}
		p.ifCurrent(func() {
			answer := p.takeAnswer()
			p.close()
			a.runStarted()
			answer(interact.BackupAsPlanned, nil)
		})
	case idPlanFull:
		if p.answer == nil {
			return
		}
		choice := interact.BackupFull
		if p.view.Full != nil && p.view.Full.Action == view.ActionAutomaticPlan {
			choice = interact.BackupAutomatic
		}
		p.takeAnswer()(choice, nil)
		p.build(false)
	case idPlanNewKeys:
		if p.answer == nil || !a.confirm(p.win.hwnd, view.NewKeysConfirm(a.opts.Config)) {
			return
		}
		p.takeAnswer()(interact.BackupNewKeys, nil)
		p.build(false)
	case idPlanCancel, win32.IDCANCEL:
		if p.answer != nil {
			answer := p.takeAnswer()
			p.close()
			answer(interact.BackupCancel, nil)
			return
		}
		p.close()
		a.cancelRun()
	case idPlanDetails:
		if p.plan != nil {
			a.showDetails(p.win.hwnd, view.PlanDetailsTitle, p.plan.Details)
		}
	case idPlanRemoves:
		p.showRemoves = !p.showRemoves
		p.build(false)
	}
}

// ifCurrent calls then when the plan follows the configuration in the file
// (GUI spec ST-2). When the file has changed, it ends this backup, which has
// written nothing yet, and plans it again in this window. Neither happens once the plan was
// answered, or while a dialog is open over it: Start looks again.
func (p *planDialog) ifCurrent(then func()) {
	a := p.a
	a.statConfig(func(changed bool) {
		if a.plan != p || p.answer == nil || !win32.IsEnabled(p.win.hwnd) {
			return
		}
		if !changed {
			then()
			return
		}
		a.replan = true
		p.stale = true
		answer := p.takeAnswer()
		p.build(false)
		answer(interact.BackupCancel, nil)
	})
}

// takeAnswer returns the pending answer and forgets it, so it is given once.
func (p *planDialog) takeAnswer() func(interact.BackupStart, error) {
	answer := p.answer
	p.answer = nil
	return answer
}

// close closes the dialog. A pending question is answered by the bridge
// when the operation is cancelled.
func (p *planDialog) close() {
	a := p.a
	if a.plan != p {
		return
	}
	a.plan = nil
	p.destroy()
	if a.shellStale {
		a.shellStale = false
		a.refreshShell()
	}
}
