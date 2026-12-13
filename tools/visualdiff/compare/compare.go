// Package compare compares two sets of GUI shots, A (the base build) and B
// (the changed build), taken in one run on one machine (docs/
// SPEC-gui-automation.md section 4): screenshots pixel by pixel, structure
// snapshots line by line. It decides only "changed or not"; whether a change
// is right stays with a person, who sees it in the report.
package compare

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Class is the outcome of comparing one shot.
type Class string

// The classes of VD-1; a changed size counts as changed.
const (
	Identical Class = "identical"
	Changed   Class = "changed"
	Added     Class = "added"
	Removed   Class = "removed"
	Unstable  Class = "unstable"
)

// Shot file suffixes: the screenshot, the structure snapshot (section 6), and
// the marker the capture writes when two shots of the same state differed
// (section 3).
const (
	PNGSuffix      = ".png"
	StructSuffix   = ".uia.txt"
	UnstableSuffix = ".unstable"
)

// Result is the comparison of one shot, by its ID.
type Result struct {
	ID    string
	Class Class
	// Pixels is the number of changed pixels outside the masks, and Box
	// their bounding box; SizeChanged is set when A and B differ in size.
	Pixels      int
	Box         image.Rectangle
	SizeChanged bool
	// Diff is the diff image of a changed screenshot: unchanged pixels
	// greyed, changed ones red, masked ones blue.
	Diff *image.NRGBA
	// HasPNG and HasStruct say which files the shot has (in A or B);
	// StructDiff is the unified diff of the structure snapshots, "" when
	// they are equal or missing.
	HasPNG, HasStruct bool
	StructDiff        string
	// Tolerated is the reason a changed shot within its tolerance counts as
	// identical (VD-2), "" otherwise.
	Tolerated string
	// Noise is the number of pixels that differed between the two runs of A;
	// they, widened, are left out of Pixels.
	Noise int
}

// Rule is a line of the masks or tolerance file: a shot ID pattern (path.
// Match syntax) and what applies to the shots it matches.
type Rule struct {
	Pattern string
	// Rect is a masked rectangle in DIP (masks file); Pixels the number of
	// changed pixels tolerated (tolerance file).
	Rect   image.Rectangle
	Pixels int
	Reason string
}

// Options are the masks and tolerances of a comparison.
type Options struct {
	Masks, Tolerances []Rule
	// Noise is the directory of a second run of build A, "" for none. What
	// differs between the two runs of A (the time of the run the windows
	// show) is noise: those pixels, widened by NoiseMarginX and NoiseMarginY,
	// are left out of the comparison of A and B (SPEC-gui-automation 4).
	Noise string
}

// How far a noise pixel is widened, in DIP: sideways a time such as
// "18:26", of which two runs may differ only in the last digit, up and down
// a little for anti-aliasing.
const (
	NoiseMarginX = 40
	NoiseMarginY = 3
)

// Compare compares the shots in the directories a and b. Shot IDs are the
// paths of their files relative to the directory, without the suffix.
func Compare(a, b string, opts Options) ([]Result, error) {
	ids := map[string]bool{}
	for _, dir := range []string{a, b} {
		found, err := shotIDs(dir)
		if err != nil {
			return nil, err
		}
		for id := range found {
			ids[id] = true
		}
	}
	var results []Result
	for id := range ids {
		r, err := compareShot(a, b, id, opts)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", id, err)
		}
		results = append(results, r)
	}
	sort.Slice(results, func(i, j int) bool { return results[i].ID < results[j].ID })
	return results, nil
}

// shotIDs returns the IDs of the shots in dir.
func shotIDs(dir string) (map[string]bool, error) {
	ids := map[string]bool{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		for _, suffix := range []string{StructSuffix, PNGSuffix, UnstableSuffix} {
			if strings.HasSuffix(rel, suffix) {
				ids[strings.TrimSuffix(rel, suffix)] = true
				break
			}
		}
		return nil
	})
	return ids, err
}

// exists reports whether the file at p exists.
func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func compareShot(a, b, id string, opts Options) (Result, error) {
	r := Result{ID: id, Class: Identical}
	file := func(dir, suffix string) string { return filepath.Join(dir, filepath.FromSlash(id)+suffix) }
	inA := exists(file(a, PNGSuffix)) || exists(file(a, StructSuffix))
	inB := exists(file(b, PNGSuffix)) || exists(file(b, StructSuffix))
	r.HasPNG = exists(file(a, PNGSuffix)) || exists(file(b, PNGSuffix))
	r.HasStruct = exists(file(a, StructSuffix)) || exists(file(b, StructSuffix))
	switch {
	case exists(file(a, UnstableSuffix)) || exists(file(b, UnstableSuffix)):
		r.Class = Unstable
		return r, nil
	case !inA:
		r.Class = Added
		return r, nil
	case !inB:
		r.Class = Removed
		return r, nil
	}

	if r.HasPNG {
		if err := comparePNG(&r, file(a, PNGSuffix), file(b, PNGSuffix), opts); err != nil {
			return r, err
		}
	}
	if r.HasStruct {
		ta, errA := os.ReadFile(file(a, StructSuffix))
		tb, errB := os.ReadFile(file(b, StructSuffix))
		switch {
		case errA != nil || errB != nil:
			r.Class = Changed
			r.StructDiff = "the structure snapshot is in only one build"
		case string(ta) != string(tb):
			r.Class = Changed
			r.StructDiff = UnifiedDiff(string(ta), string(tb))
		}
	}
	return r, nil
}

// comparePNG compares the screenshots at pa and pb into r.
func comparePNG(r *Result, pa, pb string, opts Options) error {
	if !exists(pa) || !exists(pb) {
		r.Class = Changed
		return nil
	}
	ia, err := readPNG(pa)
	if err != nil {
		return err
	}
	ib, err := readPNG(pb)
	if err != nil {
		return err
	}
	if ia.Bounds().Size() != ib.Bounds().Size() {
		r.Class, r.SizeChanged = Changed, true
		r.Box = ib.Bounds()
		return nil
	}
	mask := newMask(ia.Rect, maskRects(r.ID, opts.Masks))
	if opts.Noise != "" {
		pn := filepath.Join(opts.Noise, filepath.FromSlash(r.ID)+PNGSuffix)
		if exists(pn) {
			in, err := readPNG(pn)
			if err != nil {
				return err
			}
			r.Noise = mask.addNoise(ia, in, dpiOf(r.ID))
		}
	}
	r.Diff, r.Pixels, r.Box = pixelDiff(ia, ib, mask)
	if r.Pixels == 0 {
		r.Diff = nil
		return nil
	}
	for _, t := range opts.Tolerances {
		if match(t.Pattern, r.ID) && r.Pixels <= t.Pixels {
			r.Tolerated = t.Reason
			r.Diff = nil
			return nil
		}
	}
	r.Class = Changed
	return nil
}

func readPNG(p string) (*image.NRGBA, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", p, err)
	}
	return toNRGBA(img), nil
}

func toNRGBA(img image.Image) *image.NRGBA {
	if n, ok := img.(*image.NRGBA); ok && n.Rect.Min == (image.Point{}) {
		return n
	}
	b := img.Bounds()
	n := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(n, n.Rect, img, b.Min, draw.Src)
	return n
}

// pixelDiff compares a and b, which have the same size, outside masks. It
// returns the diff image, the number of changed pixels and their bounding
// box.
func pixelDiff(a, b *image.NRGBA, masked mask) (*image.NRGBA, int, image.Rectangle) {
	diff := image.NewNRGBA(a.Rect)
	var box image.Rectangle
	n := 0
	for y := 0; y < a.Rect.Dy(); y++ {
		for x := 0; x < a.Rect.Dx(); x++ {
			i := a.PixOffset(x, y)
			pa, pb := a.Pix[i:i+4], b.Pix[i:i+4]
			switch {
			case masked.at(x, y):
				diff.SetNRGBA(x, y, color.NRGBA{R: 0x80, G: 0x9C, B: 0xFF, A: 0xFF})
			case pa[0] != pb[0] || pa[1] != pb[1] || pa[2] != pb[2] || pa[3] != pb[3]:
				diff.SetNRGBA(x, y, color.NRGBA{R: 0xFF, A: 0xFF})
				n++
				box = box.Union(image.Rect(x, y, x+1, y+1))
			default:
				// Grey, lightened, so the change stands out.
				g := uint8((299*int(pa[0]) + 587*int(pa[1]) + 114*int(pa[2])) / 1000)
				g = 0xC0 + g/4
				diff.SetNRGBA(x, y, color.NRGBA{R: g, G: g, B: g, A: 0xFF})
			}
		}
	}
	return diff, n, box
}

// dpiOf returns the DPI an ID names ("…@144+aquatic"), 96 without one.
var dpiPattern = regexp.MustCompile(`@(\d+)`)

func dpiOf(id string) int {
	if m := dpiPattern.FindStringSubmatch(id); m != nil {
		if d, err := strconv.Atoi(m[1]); err == nil && d > 0 {
			return d
		}
	}
	return 96
}

// maskRects returns the masks of id in physical pixels: the rules give
// them in DIP, scaled by the shot's DPI (VD-3).
func maskRects(id string, rules []Rule) []image.Rectangle {
	dpi := dpiOf(id)
	px := func(v int) int { return (v*dpi + 48) / 96 }
	var out []image.Rectangle
	for _, m := range rules {
		if match(m.Pattern, id) {
			out = append(out, image.Rect(px(m.Rect.Min.X), px(m.Rect.Min.Y), px(m.Rect.Max.X), px(m.Rect.Max.Y)))
		}
	}
	return out
}

func match(pattern, id string) bool {
	ok, err := path.Match(pattern, id)
	return err == nil && ok
}

// Screen returns the screen an ID belongs to, without its DPI, theme and
// size: "gallery/create/BaseMissing@144+aquatic" is
// "gallery/create/BaseMissing". Shots of one screen are reported as one
// group (VD-5).
func Screen(id string) string {
	if i := strings.IndexAny(id, "@+"); i >= 0 {
		return id[:i]
	}
	return id
}

// Group is the shots of one screen that have the same class.
type Group struct {
	Screen string
	Class  Class
	Shots  []Result
}

// Groups returns the results that aren't identical, grouped by screen and
// class, in the order of their first shot.
func Groups(results []Result) []Group {
	var groups []Group
	index := map[string]int{}
	for _, r := range results {
		if r.Class == Identical {
			continue
		}
		key := Screen(r.ID) + "\x00" + string(r.Class)
		i, ok := index[key]
		if !ok {
			i = len(groups)
			index[key] = i
			groups = append(groups, Group{Screen: Screen(r.ID), Class: r.Class})
		}
		groups[i].Shots = append(groups[i].Shots, r)
	}
	return groups
}

// Counts returns the number of results per class.
func Counts(results []Result) map[Class]int {
	c := map[Class]int{}
	for _, r := range results {
		c[r.Class]++
	}
	return c
}

// ExitCode is 0 when every shot is identical, 1 otherwise (VD-6).
func ExitCode(results []Result) int {
	for _, r := range results {
		if r.Class != Identical {
			return 1
		}
	}
	return 0
}

// ParseRules reads a masks or tolerance file: one rule per line, "#"
// starts a comment. A mask is "<pattern> <x>,<y>,<w>,<h> <reason>" in DIP,
// a tolerance "<pattern> <pixels> <reason>". A rule without a reason is an
// error: every exception says why.
func ParseRules(text string, masks bool) ([]Rule, error) {
	var rules []Rule
	for n, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) < 3 {
			return nil, fmt.Errorf("line %d: want <pattern> <value> <reason>", n+1)
		}
		r := Rule{Pattern: f[0], Reason: strings.Join(f[2:], " ")}
		if _, err := path.Match(r.Pattern, ""); err != nil {
			return nil, fmt.Errorf("line %d: pattern %q: %w", n+1, r.Pattern, err)
		}
		if masks {
			v := strings.Split(f[1], ",")
			if len(v) != 4 {
				return nil, fmt.Errorf("line %d: want x,y,w,h, got %q", n+1, f[1])
			}
			var xywh [4]int
			for i, s := range v {
				d, err := strconv.Atoi(s)
				if err != nil || d < 0 {
					return nil, fmt.Errorf("line %d: %q is not a size in DIP", n+1, s)
				}
				xywh[i] = d
			}
			r.Rect = image.Rect(xywh[0], xywh[1], xywh[0]+xywh[2], xywh[1]+xywh[3])
		} else {
			d, err := strconv.Atoi(f[1])
			if err != nil || d < 0 {
				return nil, fmt.Errorf("line %d: %q is not a number of pixels", n+1, f[1])
			}
			r.Pixels = d
		}
		rules = append(rules, r)
	}
	return rules, nil
}

// mask marks the pixels of a shot left out of the comparison.
type mask struct {
	w, h int
	on   []bool
}

// newMask returns the mask of the rectangles rects within bounds.
func newMask(bounds image.Rectangle, rects []image.Rectangle) mask {
	m := mask{w: bounds.Dx(), h: bounds.Dy(), on: make([]bool, bounds.Dx()*bounds.Dy())}
	for _, r := range rects {
		m.fill(r)
	}
	return m
}

func (m mask) at(x, y int) bool { return m.on[y*m.w+x] }

// fill marks the rectangle r, clipped to the shot.
func (m mask) fill(r image.Rectangle) {
	r = r.Intersect(image.Rect(0, 0, m.w, m.h))
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			m.on[y*m.w+x] = true
		}
	}
}

// addNoise marks every pixel that differs between a and n, two runs of the
// same build, widened by the noise margins at dpi, and returns how many
// pixels differed. Shots of another size add nothing.
func (m mask) addNoise(a, n *image.NRGBA, dpi int) int {
	if a.Rect != n.Rect {
		return 0
	}
	mx, my := (NoiseMarginX*dpi+48)/96, (NoiseMarginY*dpi+48)/96
	count := 0
	for y := 0; y < m.h; y++ {
		for x := 0; x < m.w; x++ {
			i := a.PixOffset(x, y)
			if string(a.Pix[i:i+4]) != string(n.Pix[i:i+4]) {
				count++
				m.fill(image.Rect(x-mx, y-my, x+mx+1, y+my+1))
			}
		}
	}
	return count
}
