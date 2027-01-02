package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/phsc84/restoresafe/internal/problem"

	"go.yaml.in/yaml/v4"
)

// Update brings the configuration file at path up to date (GUI spec
// ST-10): it removes the retired settings, adds the missing ones with their
// value and explanation from config-SAMPLE.yaml, and writes the new values of
// Config.NewValues. It first saves a copy of the file next to it and returns
// the copy's path; "" when there was nothing to do. The new file is written
// only when it loads, has nothing more to update, and gives the same
// configuration as before except for the new values.
func Update(path string, now time.Time) (string, error) { return update(path, false, now) }

// UpdateKeeping is Update for a user who keeps the values of
// Config.NewValues: they get a mark, so that they aren't listed again.
func UpdateKeeping(path string, now time.Time) (string, error) { return update(path, true, now) }

func update(path string, keep bool, now time.Time) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", problem.Errorf("config.yaml can't be read: %w.", err)
	}
	before, err := parse(data)
	if err != nil {
		return "", err
	}
	if len(before.MissingKeys) == 0 && len(before.RetiredKeys) == 0 && len(before.NewValues) == 0 {
		return "", nil
	}
	want := *before
	if !keep {
		if want, err = before.with(before.NewValues); err != nil {
			return "", err
		}
	}
	text, err := updated(data, before.NewValues, keep, now)
	if err != nil {
		return "", err
	}
	after, err := parse(text)
	switch {
	case err != nil:
	case len(after.MissingKeys) > 0:
		err = fmt.Errorf("still missing: %s", strings.Join(after.MissingKeys, ", "))
	case len(after.RetiredKeys) > 0:
		err = fmt.Errorf("still there: %s", after.RetiredKeys[0].Key)
	case len(after.NewValues) > 0:
		err = fmt.Errorf("still %s: %s", after.NewValues[0].Used, after.NewValues[0].Key)
	case !reflect.DeepEqual(effective(&want), effective(after)):
		err = errors.New("the values would change")
	}
	if err != nil {
		return "", problem.Errorf("RestoreSafe couldn't update %s: %v.", problem.Path(path), err).WithRemedyOnOwnLine(byHand)
	}

	backup, err := saveCopy(path, data, now)
	if err != nil {
		return "", problem.Errorf("The copy of config.yaml can't be saved: %w.", err).WithRemedyOnOwnLine("Check that you may write to the folder of the config file.")
	}
	if err := writeFile(path, text); err != nil {
		return "", problem.Errorf("config.yaml can't be written: %w.", err).WithRemedyOnOwnLine("Check that the file isn't read-only, or add the settings by hand.")
	}
	return backup, nil
}

// saveCopy saves data, the contents of the configuration file at path, next to
// it and returns the path of the copy. Its name has the time; an earlier copy
// is never overwritten.
func saveCopy(path string, data []byte, now time.Time) (string, error) {
	for {
		name := path + "." + now.Format("2006-01-02_150405") + ".bak"
		f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode(path))
		if errors.Is(err, fs.ErrExist) {
			now = now.Add(time.Second)
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(data)
		if err = errors.Join(err, f.Close()); err != nil {
			os.Remove(name) //nolint:errcheck // best effort; the error that matters is err
			return "", err
		}
		return name, nil
	}
}

// testHookReplace lets a test fail or watch the replacement of the file before a
// step: "copied" (only UpdateComments; tmp is the copy), "write" or "rename"
// (tmp is the temporary file).
var testHookReplace func(step, tmp string) error

func replaceStep(step, tmp string) error {
	if testHookReplace == nil {
		return nil
	}
	return testHookReplace(step, tmp)
}

// replaceFile writes data to a temporary file next to path and renames it
// over path, so path is either the old or the new file, never a part.
func replaceFile(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if err = replaceStep("write", name); err == nil {
		_, err = tmp.Write(data)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(name, mode)
	}
	if err == nil {
		err = replaceStep("rename", name)
	}
	if err == nil {
		err = os.Rename(name, path)
	}
	if err != nil {
		os.Remove(name) //nolint:errcheck // best effort; the error that matters is err
	}
	return err
}

// effective returns c with every default made explicit, so two
// configurations compare equal when they do the same.
func effective(c *Config) Config {
	e := *c
	e.MissingKeys, e.RetiredKeys, e.NewValues, e.ExcludeMatcher = nil, nil, nil, nil
	if len(e.Exclude) == 0 {
		e.Exclude = nil
	}
	days := c.ReminderLimit()
	e.ReminderDays = &days
	enabled := c.Differential.IsEnabled()
	e.Differential.Enabled = &enabled
	e.Differential.FullBackupIntervalDays = c.Differential.IntervalDays()
	e.Differential.MaxSizePercent = c.Differential.SizePercent()
	return e
}

// byHand is the remedy when RestoreSafe can't update the file.
const byHand = "Add the missing settings and remove the ones no longer used by hand; config-SAMPLE.yaml describes every setting."

// updated returns data with the retired settings removed, with the comment
// lines directly above them, the values replaced, or marked if keep is set, and
// the missing settings added: keys of a block that exists at the end of that block, everything else
// at the end of the file. The other lines of data are kept as they are.
func updated(data []byte, values []NewValue, keep bool, now time.Time) ([]byte, error) {
	doc, err := document(data)
	if err != nil {
		return nil, err
	}
	root := topMapping(doc)
	if root == nil || root.Style&yaml.FlowStyle != 0 {
		return nil, errFlowStyle()
	}
	eol := "\n"
	if strings.Contains(string(data), "\r\n") {
		eol = "\r\n"
	}
	lines := textLines(data)
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	lines, err = withNewValues(root, lines, values, keep)
	if err != nil {
		return nil, problem.Errorf("RestoreSafe can't change config.yaml: %w.", err).WithRemedyOnOwnLine(byHand)
	}
	drop, err := retiredLines(root, lines)
	if err != nil {
		return nil, err
	}
	added, err := addedSettings(root)
	if err != nil {
		return nil, err
	}

	var out []string
	for i, line := range lines {
		if !drop[i+1] {
			out = append(out, line)
		}
		out = append(out, added.after[i+1]...)
	}
	if len(added.atEnd) > 0 {
		out = append(out, "", "# Settings added by RestoreSafe on "+now.Format("2006-01-02")+" with their default values.")
		for _, t := range added.atEnd {
			out = append(out, "")
			out = append(out, t...)
		}
	}
	return []byte(strings.Join(out, eol) + eol), nil
}

// textLines returns the lines of data, the contents of a configuration file,
// without their ends.
func textLines(data []byte) []string {
	return strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
}

func errFlowStyle() error {
	return problem.New("config.yaml is written in YAML flow style ({ … }), so RestoreSafe can't change it.").WithRemedyOnOwnLine(byHand)
}

// additions are the lines of missing settings and where they go.
type additions struct {
	after map[int][]string // after line n (1-based) of the file
	atEnd [][]string       // one entry per setting or block
}

// addedSettings returns the lines of the settings root misses, with their
// values and comments from config-SAMPLE.yaml.
func addedSettings(root *yaml.Node) (additions, error) {
	entry := func(key, indent string) []string {
		_, name, nested := strings.Cut(key, ".")
		if !nested {
			name = key
		}
		var out []string
		for _, c := range currentSample.comments[key] {
			out = append(out, indent+strings.TrimSpace(c))
		}
		return append(out, indent+name+": "+DefaultOf(key))
	}

	a := additions{after: make(map[int][]string)}
	for _, key := range missingKeys(root) {
		block, _, nested := strings.Cut(key, ".")
		keys := blockKeys(key)
		switch {
		case nested:
			_, b := lookup(root, block)
			if b.Style&yaml.FlowStyle != 0 {
				return a, errFlowStyle()
			}
			indent := strings.Repeat(" ", b.Content[0].Column-1)
			after := lastLine(b)
			a.after[after] = append(a.after[after], entry(key, indent)...)
		case len(keys) > 0:
			k, v := lookup(root, key)
			if k != nil {
				// "differential:" without keys: they go right below it.
				if v.Kind != yaml.ScalarNode || v.Value != "" {
					return a, errFlowStyle()
				}
				for _, child := range keys {
					a.after[k.Line] = append(a.after[k.Line], entry(key+"."+child, "  ")...)
				}
				continue
			}
			lines := entry(key, "")
			lines[len(lines)-1] = key + ":"
			for _, child := range keys {
				lines = append(lines, entry(key+"."+child, "  ")...)
			}
			a.atEnd = append(a.atEnd, lines)
		default:
			a.atEnd = append(a.atEnd, entry(key, ""))
		}
	}
	return a, nil
}

// configLines are the lines of config.yaml; the methods count from 1.
type configLines []string

// blank reports whether line n is empty or outside the file.
func (l configLines) blank(n int) bool {
	return n < 1 || n > len(l) || strings.TrimSpace(l[n-1]) == ""
}

func (l configLines) indent(n int) int {
	return len(l[n-1]) - len(strings.TrimLeft(l[n-1], " "))
}

// valueEnd returns the last line of the value v of the key k: it goes on
// while lines are indented deeper than the key, or start a list item at its
// column; blank lines inside count.
func (l configLines) valueEnd(k, v *yaml.Node) int {
	col := k.Column - 1
	last := max(k.Line, lastLine(v))
	for n := last + 1; n <= len(l); n++ {
		if l.blank(n) {
			continue
		}
		item := v.Kind == yaml.SequenceNode && l.indent(n) == col && strings.HasPrefix(strings.TrimSpace(l[n-1]), "-")
		if l.indent(n) <= col && !item {
			break
		}
		last = n
	}
	return last
}

// commentStart returns the first of the comment lines directly above line n
// at the indentation col, n without any.
func (l configLines) commentStart(n, col int) int {
	for n > 1 && !l.blank(n-1) && l.indent(n-1) == col && strings.HasPrefix(strings.TrimSpace(l[n-2]), "#") {
		n--
	}
	return n
}

// retiredLines returns the lines (1-based) of the retired settings of root:
// the key, the lines of its value, the comment lines directly above it at
// its indentation, and one blank line when it stood between two.
func retiredLines(root *yaml.Node, lines configLines) (map[int]bool, error) {
	drop := make(map[int]bool)
	for _, key := range RetiredKeys {
		m, name := root, key
		if block, child, nested := strings.Cut(key, "."); nested {
			_, m = lookup(root, block)
			name = child
		}
		k, v := lookup(m, name)
		if k == nil {
			continue
		}
		if m.Style&yaml.FlowStyle != 0 {
			return nil, errFlowStyle()
		}
		first, last := lines.commentStart(k.Line, k.Column-1), lines.valueEnd(k, v)
		for n := first; n <= last; n++ {
			drop[n] = true
		}
		if lines.blank(first-1) && lines.blank(last+1) && first > 1 {
			drop[first-1] = true
		}
	}
	return drop, nil
}

// lastLine returns the last line that n or any node below it starts on.
func lastLine(n *yaml.Node) int {
	last := n.Line
	for _, c := range n.Content {
		last = max(last, lastLine(c))
	}
	return last
}
