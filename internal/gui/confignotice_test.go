package gui

import (
	"testing"

	"github.com/phsc84/restoresafe/internal/config"
	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

// testConfigNotice opens the window for cfg without its message loop.
func testConfigNotice(t *testing.T, cfg *config.Config) *configNotice {
	t.Helper()
	theme, win := testTheme(t)
	a := &app{hwnd: win, theme: theme, opts: Options{Config: cfg, ConfigPath: `C:\RestoreSafe\config.yaml`}}
	d, err := a.newConfigNotice(view.ConfigNoticeOf(cfg, a.opts.ConfigPath))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.win.destroy)
	return d
}

// ST-10: the explanations and the choices follow each other without
// overlapping, and nothing is cut; the window fits the screen, where the
// explanations scroll when there are too many.
func TestConfigNoticeLayout(t *testing.T) {
	short := &config.Config{MissingKeys: []string{"reminder_days"}}
	long := &config.Config{RetiredKeys: []config.Retired{{Key: "io_diagnostics", Line: 4}, {Key: "yubikey_spare", Line: 5}}, NewValues: []config.NewValue{{Key: "argon2.time", Used: "3", Now: "2"}, {Key: "argon2.memory_mb", Used: "512", Now: "4096"}}}
	long.MissingKeys = append(long.MissingKeys, "split_size_mb", "retention_keep", "differential", "exclude", "on_unreadable_file",
		"log_level", "verify_after_backup", "reminder_days", "authentication_mode", "recovery_code", "password_min_length", "argon2")
	for name, cfg := range map[string]*config.Config{"short": short, "long": long} {
		d := testConfigNotice(t, cfg)
		area, hints := win32.WindowRect(d.win.panel.HWND()), win32.WindowRect(d.hints.HWND())
		if hints.Top <= area.Top || hints.Left < area.Left || hints.Right > area.Right || d.hintStack.width > win32.ClientRect(d.hints.HWND()).Width() {
			t.Errorf("%s: explanations at %v, %d wide, in %v", name, hints, d.hintStack.width, area)
		}
		if scrolls := d.hintStack.height() > hints.Height(); scrolls != (name == "long") {
			t.Errorf("%s: %d px of explanations in %d", name, d.hintStack.height(), hints.Height())
		}
		last := hints.Bottom
		for _, h := range d.cards {
			r := win32.WindowRect(h)
			if r.Top <= last || r.Bottom > area.Bottom || r.Left < area.Left || r.Right > area.Right {
				t.Errorf("%s: the choice %q at %v, below %d, in %v", name, win32.Text(h), r, last, area)
			}
			last = r.Bottom
		}
		work, _, ok := win32.MonitorOf(win32.WindowRect(d.win.owner))
		if r := win32.WindowRect(d.win.hwnd); ok && (r.Top < work.Top || r.Bottom > work.Bottom) {
			t.Errorf("%s: the window is at %v, the screen %v", name, r, work)
		}
	}
}

func TestConfigNoticeChoices(t *testing.T) {
	for id, want := range map[uint16]uint16{
		idNoticeUpdate: idNoticeUpdate, idNoticeEdit: idNoticeEdit, idNoticeLater: idNoticeLater,
		win32.IDCANCEL: idNoticeLater, // Esc and the close button
	} {
		d := testConfigNotice(t, &config.Config{MissingKeys: []string{"reminder_days"}})
		if d.command(id); d.choice != want {
			t.Errorf("%d: choice %d, want %d", id, d.choice, want)
		}
	}
}

// Each choice says what it does in one line, at every scaling: a card cuts
// off the rest, and letters don't grow exactly with the scaling.
func TestConfigNoticeChoicesFit(t *testing.T) {
	n := view.ConfigNoticeOf(&config.Config{MissingKeys: []string{"reminder_days"}}, `C:\RestoreSafe\config.yaml`)
	for _, dpi := range []widget.Scale{96, 120, 144, 168, 192, 240} {
		fonts, err := widget.NewFonts(dpi)
		if err != nil {
			t.Fatal(err)
		}
		// safekit draws the text between two paddings, right of the icon (20)
		// and a gap (8).
		room := dpi.Px(noticeWidth - 2*noticeMargin - 2*widget.CardPadding - 20 - 8)
		for _, c := range n.Choices {
			if w, _ := fonts.Measure(c.Text, widget.TextSmall); w > room {
				t.Errorf("at %d dpi, %q is %d px wide, the card has %d", dpi, c.Text, w, room)
			}
		}
		fonts.Close()
	}
}
