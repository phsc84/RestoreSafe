package compare

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// shot writes a w×h PNG filled white, with the pixels in dots red, as the
// shot id in dir.
func shot(t *testing.T, dir, id string, w, h int, dots ...image.Point) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF})
		}
	}
	for _, p := range dots {
		img.SetNRGBA(p.X, p.Y, color.NRGBA{0xFF, 0, 0, 0xFF})
	}
	p := filepath.Join(dir, filepath.FromSlash(id)+PNGSuffix)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func byID(results []Result) map[string]Result {
	m := map[string]Result{}
	for _, r := range results {
		m[r.ID] = r
	}
	return m
}

// Every class of VD-1, from one pair of directories.
func TestCompareClassifiesEveryShot(t *testing.T) {
	t.Parallel()
	a, b := t.TempDir(), t.TempDir()
	shot(t, a, "gallery/create/Protected@96", 20, 10)
	shot(t, b, "gallery/create/Protected@96", 20, 10)
	shot(t, a, "gallery/create/Protected@144", 30, 15)
	shot(t, b, "gallery/create/Protected@144", 30, 15, image.Pt(3, 4), image.Pt(7, 9))
	shot(t, a, "gallery/plan/full@96", 20, 10)
	shot(t, b, "gallery/plan/full@96", 21, 10)
	shot(t, b, "gallery/plan/new-keys@96", 20, 10)
	shot(t, a, "gallery/settings/old@96", 20, 10)
	shot(t, a, "flow/smoke/plan@96", 20, 10)
	shot(t, b, "flow/smoke/plan@96", 20, 10)
	write(t, b, "flow/smoke/plan@96"+UnstableSuffix, "")

	results, err := Compare(a, b, Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := byID(results)
	for id, want := range map[string]Class{
		"gallery/create/Protected@96":  Identical,
		"gallery/create/Protected@144": Changed,
		"gallery/plan/full@96":         Changed,
		"gallery/plan/new-keys@96":     Added,
		"gallery/settings/old@96":      Removed,
		"flow/smoke/plan@96":           Unstable,
	} {
		if got[id].Class != want {
			t.Errorf("%s: %s, want %s", id, got[id].Class, want)
		}
	}
	if r := got["gallery/create/Protected@144"]; r.Pixels != 2 || r.Box != image.Rect(3, 4, 8, 10) || r.Diff == nil {
		t.Errorf("changed pixels: %d in %v", r.Pixels, r.Box)
	}
	if r := got["gallery/plan/full@96"]; !r.SizeChanged {
		t.Errorf("a changed size must be reported: %+v", r)
	}
	if ExitCode(results) != 1 {
		t.Error("anything not identical must give exit code 1")
	}
	if ExitCode([]Result{got["gallery/create/Protected@96"]}) != 0 {
		t.Error("only identical shots must give exit code 0")
	}
}

// Masks are given in DIP and scaled to the shot's DPI (VD-3); a tolerance
// lets a known number of pixels pass, with its reason (VD-2).
func TestMasksAndTolerances(t *testing.T) {
	t.Parallel()
	a, b := t.TempDir(), t.TempDir()
	// At 192 dpi a mask of 0,0,2,2 DIP covers 0,0 – 4,4 physical.
	shot(t, a, "flow/smoke/result@192", 10, 10)
	shot(t, b, "flow/smoke/result@192", 10, 10, image.Pt(3, 3))
	shot(t, a, "flow/smoke/plan@96", 10, 10)
	shot(t, b, "flow/smoke/plan@96", 10, 10, image.Pt(1, 1), image.Pt(2, 2))
	masks, err := ParseRules("# times\nflow/smoke/result@* 0,0,2,2 the time of the run\n", true)
	if err != nil {
		t.Fatal(err)
	}
	tol, err := ParseRules("flow/smoke/plan@* 2 anti-aliased corner\n", false)
	if err != nil {
		t.Fatal(err)
	}
	results, err := Compare(a, b, Options{Masks: masks, Tolerances: tol})
	if err != nil {
		t.Fatal(err)
	}
	got := byID(results)
	if r := got["flow/smoke/result@192"]; r.Class != Identical || r.Pixels != 0 {
		t.Errorf("a masked change: %+v", r)
	}
	if r := got["flow/smoke/plan@96"]; r.Class != Identical || r.Tolerated != "anti-aliased corner" {
		t.Errorf("a tolerated change: %+v", r)
	}

	tol[0].Pixels = 1
	results, _ = Compare(a, b, Options{Masks: masks, Tolerances: tol})
	if r := byID(results)["flow/smoke/plan@96"]; r.Class != Changed {
		t.Errorf("a change above its tolerance: %+v", r)
	}
}

func TestParseRulesRefusesRulesWithoutAReason(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		text  string
		masks bool
	}{
		{"gallery/* 0,0,10,10", true},
		{"gallery/* 0,0,10 reason", true},
		{"gallery/* a,0,10,10 reason", true},
		{"gallery/* -3 reason", false},
		{"[ 3 reason", false},
	} {
		if _, err := ParseRules(tc.text, tc.masks); err == nil {
			t.Errorf("%q must be refused", tc.text)
		}
	}
}

// Structure snapshots are diffed as text (SS-3); a changed line makes the
// shot changed even when the pixels are equal.
func TestStructureSnapshotsAreDiffed(t *testing.T) {
	t.Parallel()
	a, b := t.TempDir(), t.TempDir()
	shot(t, a, "gallery/create/Protected@96", 10, 10)
	shot(t, b, "gallery/create/Protected@96", 10, 10)
	write(t, a, "gallery/create/Protected@96"+StructSuffix, "pane Create backup\nbutton Back up now… 401 0,0,96,32\ntext Your folders are protected\n")
	write(t, b, "gallery/create/Protected@96"+StructSuffix, "pane Create backup\nbutton Back up now… 401 0,8,96,32\ntext Your folders are protected\n")
	write(t, a, "gallery/settings/Protected@96"+StructSuffix, "pane Settings\n")
	write(t, b, "gallery/settings/Protected@96"+StructSuffix, "pane Settings\n")
	results, err := Compare(a, b, Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := byID(results)
	r := got["gallery/create/Protected@96"]
	if r.Class != Changed || r.Pixels != 0 || !strings.Contains(r.StructDiff, "- button Back up now… 401 0,0,96,32\n+ button Back up now… 401 0,8,96,32") {
		t.Fatalf("structure change: %+v", r)
	}
	if got["gallery/settings/Protected@96"].Class != Identical {
		t.Error("equal structure snapshots without a screenshot are identical")
	}
}

func TestUnifiedDiffShowsContextAndHunks(t *testing.T) {
	t.Parallel()
	a := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n"
	b := "1\n2\nthree\n4\n5\n6\n7\n8\n9\n10\neleven\n"
	want := "@@ line 1\n  1\n  2\n- 3\n+ three\n  4\n  5\n@@ line 9\n  9\n  10\n+ eleven\n"
	if got := UnifiedDiff(a, b); got != want {
		t.Fatalf("diff\n%s\nwant\n%s", got, want)
	}
	if UnifiedDiff(a, a) != "" {
		t.Fatal("equal texts have no diff")
	}
	if got := UnifiedDiff("", "x\n"); got != "@@ line 1\n+ x\n" {
		t.Fatalf("from nothing: %q", got)
	}
}

// One change of a screen is one group, whatever the DPIs and themes it
// shows in (VD-5).
func TestGroupsByScreen(t *testing.T) {
	t.Parallel()
	results := []Result{
		{ID: "gallery/settings/Protected@96", Class: Changed},
		{ID: "gallery/settings/Protected@144+aquatic", Class: Changed},
		{ID: "gallery/settings/Protected@192", Class: Changed},
		{ID: "gallery/create/Protected@96", Class: Identical},
		{ID: "gallery/plan/new-keys@96", Class: Added},
	}
	g := Groups(results)
	if len(g) != 2 || g[0].Screen != "gallery/settings/Protected" || len(g[0].Shots) != 3 || g[1].Class != Added {
		t.Fatalf("groups %+v", g)
	}
	if Screen("flow/smoke/plan") != "flow/smoke/plan" || dpiOf("flow/smoke/plan") != 96 || dpiOf("a@144+min") != 144 {
		t.Fatal("IDs without DPI are at 96 dpi")
	}
}

// The report is one HTML file with the images of what changed next to it,
// and a review list; an all-identical run says there is nothing to review.
func TestWriteReport(t *testing.T) {
	t.Parallel()
	a, b, out := t.TempDir(), t.TempDir(), t.TempDir()
	shot(t, a, "gallery/create/Protected@96", 10, 10)
	shot(t, b, "gallery/create/Protected@96", 10, 10, image.Pt(5, 5))
	shot(t, a, "gallery/settings/Protected@96", 10, 10)
	shot(t, b, "gallery/settings/Protected@96", 10, 10)
	results, err := Compare(a, b, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteReport(out, a, b, results, []Fact{{"A", "v2.1.3"}, {"B", "<working tree>"}}); err != nil {
		t.Fatal(err)
	}
	html, err := os.ReadFile(filepath.Join(out, "report.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"&lt;working tree&gt;", "img/diff/gallery/create/Protected@96.png", "[ ] gallery/create/Protected: changed (@96)", "1 identical shots"} {
		if !strings.Contains(string(html), want) {
			t.Errorf("report lacks %q", want)
		}
	}
	for _, f := range []string{"img/a/gallery/create/Protected@96.png", "img/b/gallery/create/Protected@96.png", "img/diff/gallery/create/Protected@96.png"} {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(f))); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "img", "a", "gallery", "settings")); !os.IsNotExist(err) {
		t.Error("identical shots are not copied")
	}

	same := t.TempDir()
	results, _ = Compare(a, a, Options{})
	if err := WriteReport(same, a, a, results, nil); err != nil {
		t.Fatal(err)
	}
	if html, _ := os.ReadFile(filepath.Join(same, "report.html")); !strings.Contains(string(html), "nothing to review") {
		t.Error("an all-identical report must say there is nothing to review")
	}
}

// What differs between two runs of A (the minutes of "today, 18:26") is
// noise: it is masked, widened by the noise margins, so that B's time,
// which may differ in another digit, doesn't count; a change further away
// does (SPEC-gui-automation 7.2).
func TestNoiseOfASecondRunIsMasked(t *testing.T) {
	t.Parallel()
	a, n, b := t.TempDir(), t.TempDir(), t.TempDir()
	// At 96 dpi the margins are 40 px sideways and 3 px up and down.
	shot(t, a, "shots/backup-1@96", 200, 20)
	shot(t, n, "shots/backup-1@96", 200, 20, image.Pt(60, 10))
	shot(t, b, "shots/backup-1@96", 200, 20, image.Pt(30, 12))
	shot(t, a, "shots/backups@96", 200, 20)
	shot(t, n, "shots/backups@96", 200, 20, image.Pt(60, 10))
	shot(t, b, "shots/backups@96", 200, 20, image.Pt(30, 12), image.Pt(150, 10))
	shot(t, a, "shots/verify@96", 200, 20)
	shot(t, n, "shots/verify@96", 100, 20)
	shot(t, b, "shots/verify@96", 200, 20, image.Pt(30, 12))
	results, err := Compare(a, b, Options{Noise: n})
	if err != nil {
		t.Fatal(err)
	}
	got := byID(results)
	if r := got["shots/backup-1@96"]; r.Class != Identical || r.Noise != 1 {
		t.Errorf("a change within the noise's margins: %+v", r)
	}
	if r := got["shots/backups@96"]; r.Class != Changed || r.Pixels != 1 || r.Box != image.Rect(150, 10, 151, 11) {
		t.Errorf("a change outside the noise's margins: %+v", r)
	}
	if r := got["shots/verify@96"]; r.Class != Changed || r.Noise != 0 {
		t.Errorf("a noise shot of another size masks nothing: %+v", r)
	}
}
