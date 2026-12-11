package gui

import (
	"time"

	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/gui/widget"
	"github.com/phsc84/restoresafe/internal/gui/win32"
	"github.com/phsc84/restoresafe/internal/workflow/interact"
)

// Control IDs of the Verify window.
const (
	idVerifyStart = 461 + iota
	idVerifyCancel
	idVerifyDetails
)

const verifyClass = "RestoreSafeVerify"

// verifyDialog is the Verify window (GUI spec figure 7.3), the
// verification's plan, a planWindow like the Create backup window (6.1). It
// opens when the verification starts, with a marquee until the workflow
// sends its plan, and Start answers the workflow's start question; then it
// closes and the progress card on Restore backup takes over (BK-8).
type verifyDialog struct {
	*planWindow

	plan *interact.VerifyPlan
	// what names the selection: "today, 09:12"; hidden counts the sets of
	// that backup the folder filter left out.
	what   string
	hidden int
	// answer answers ConfirmStart; nil while no question is open.
	answer func(bool, error)
	// ended is set when the verification ended before it started, err why.
	ended bool
	err   error
	view  view.VerifyPlanView
}

// openVerifyDialog opens the Verify window in its waiting state.
func (a *app) openVerifyDialog(what string, hidden int) {
	if a.verify != nil {
		return
	}
	w, err := a.newPlanWindow(verifyClass, view.VerifyTitle)
	if err != nil {
		return
	}
	d := &verifyDialog{planWindow: w, what: what, hidden: hidden}
	a.verify = d
	w.show(d.build, d.command, idVerifyStart)
}

// setPlan shows the workflow's plan; Start waits for its question.
func (d *verifyDialog) setPlan(p interact.VerifyPlan) {
	d.plan = &p
	d.build(false)
}

// ask enables Start; the answer goes to the workflow.
func (d *verifyDialog) ask(answer func(bool, error)) {
	d.answer = answer
	d.build(false)
	d.focus()
}

// build creates the controls for the current state and sizes the window to
// them, as the Create backup window does.
func (d *verifyDialog) build(place bool) {
	pal := d.win.theme.Palette
	st := d.begin(d.plan != nil)
	switch {
	case d.plan == nil && d.ended:
		d.view = view.VerifyPlanView{Cancel: view.Button{Text: view.ButtonCancel, Action: view.ActionCancel, Enabled: true}}
		st.para(issueOf(d.err), widget.TextBody, pal.Error, view.GlyphError)
	case d.plan == nil:
		d.view = view.VerifyPlanView{Cancel: view.Button{Text: view.ButtonCancel, Action: view.ActionCancel, Enabled: true}}
		d.waiting(st)
	default:
		d.view = view.VerifyPlanOf(*d.plan, d.what, d.hidden, time.Now())
		if d.ended {
			d.view.Start = nil // only Cancel is left, as in a blocked Create backup window (BP-5)
			if d.err != nil && !d.plan.HasErrors() {
				d.view.Issues = append(d.view.Issues, view.IssueLine{Text: issueOf(d.err), Tone: view.ToneError, Glyph: view.GlyphError})
			}
		}
		d.content(st)
	}

	// Start and Cancel at the right, as in the Create backup window.
	var right []win32.HWND
	if v := d.view; v.Start != nil {
		d.start = d.button(*v.Start, idVerifyStart, true, d.answer == nil)
		right = append(right, d.start)
	}
	right = append(right, d.button(d.view.Cancel, idVerifyCancel, false, false))
	d.finish(nil, right, place)
}

// content adds the plan: heading, folders, lines, note, issues.
func (d *verifyDialog) content(st *stack) {
	t := d.win.theme
	pal := t.Palette
	v := d.view
	panel := d.win.panel
	st.row(stackLineHeight, cell{hwnd: panel.Label(v.Heading, widget.TextStrong, pal.Text), fill: true})
	st.gap(10)
	d.table.set(v.Folders)
	d.table.add(st)
	for _, line := range []view.PlanLine{v.Read, v.Unlock} {
		st.labeled(line.Label, line.Text, pal.Text, line.Glyph)
		st.gap(4)
	}
	st.gap(8)
	st.para(v.Note, widget.TextSmall, pal.TextSecondary, view.GlyphInfo)
	if v.Hidden != "" {
		st.gap(6)
		st.para(v.Hidden, widget.TextSmall, pal.TextSecondary, view.GlyphInfo)
	}
	for _, issue := range v.Issues {
		st.gap(6)
		st.para(issue.Text, widget.TextBody, toneColor(pal, issue.Tone), issue.Glyph)
	}
	st.gap(8)
	st.row(stackLineHeight, cell{hwnd: d.link(v.Details, idVerifyDetails), dip: 120})
}

func (d *verifyDialog) command(id uint16) {
	a := d.a
	switch id {
	case idVerifyStart:
		if d.answer == nil {
			return
		}
		answer := d.takeAnswer()
		d.close()
		a.runStarted()
		answer(true, nil)
	case idVerifyCancel, win32.IDCANCEL:
		if d.answer != nil {
			answer := d.takeAnswer()
			d.close()
			answer(false, nil)
			return
		}
		d.close()
		a.cancelRun()
	case idVerifyDetails:
		if d.plan != nil {
			a.showDetails(d.win.hwnd, view.VerifyDetailsTitle, d.plan.Details)
		}
	}
}

// workerDone keeps the window open when the verification ended before it
// started (a blocked plan): it shows why, and Cancel closes it. It reports
// whether it took care of the end.
func (d *verifyDialog) workerDone() bool {
	r := d.a.machine.Current()
	if r == nil || !r.Started.IsZero() {
		d.close()
		return false
	}
	d.a.machine.Dismiss()
	d.answer, d.ended, d.err = nil, true, r.Err
	d.build(false)
	d.focus()
	return true
}

// issueOf is a workflow error without "Remedy:".
func issueOf(err error) string {
	if err == nil {
		return ""
	}
	return view.ErrorText(err)
}

// takeAnswer returns the pending answer and forgets it, so it is given once.
func (d *verifyDialog) takeAnswer() func(bool, error) {
	answer := d.answer
	d.answer = nil
	return answer
}

// close closes the window. A pending question is answered by the bridge
// when the operation is cancelled.
func (d *verifyDialog) close() {
	a := d.a
	if a.verify != d {
		return
	}
	a.verify = nil
	d.destroy()
}
