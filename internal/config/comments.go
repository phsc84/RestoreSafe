package config

import (
	"embed"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/phsc84/restoresafe/internal/problem"

	"go.yaml.in/yaml/v4"
)

// releasedFiles are the config-SAMPLE.yaml files of earlier versions, each
// named after the first version that had it.
//
//go:embed samples/*.yaml
var releasedFiles embed.FS

// releasedSamples returns what the samples of earlier versions say.
var releasedSamples = sync.OnceValue(func() []sample {
	files, err := releasedFiles.ReadDir("samples")
	if err != nil {
		panic(err) // embedded, as in mustSample
	}
	var out []sample
	for _, f := range files {
		data, err := releasedFiles.ReadFile("samples/" + f.Name())
		if err != nil {
			panic(err)
		}
		out = append(out, mustSample(data))
	}
	return out
})

// UpdateComments brings the explanations in the configuration file at path
// up to date (GUI spec 11.6): one that is word for word that of an earlier
// config-SAMPLE.yaml is replaced by the present one. Everything else stays as
// it is, the user's own comments and explanations the user has changed too.
// It first saves a copy of the file next to it and returns the copy's path;
// "" when there was nothing to do. A file that doesn't load is left alone.
func UpdateComments(path string, now time.Time) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", nil //nolint:nilerr // Load says so
	}
	text, err := withPresentComments(data)
	if err != nil {
		return "", commentsError(err)
	}
	if text == nil {
		return "", nil
	}
	backup, err := saveCopy(path, data, now)
	if err != nil {
		return "", commentsError(err)
	}
	written, err := replaceUnchanged(path, data, text, backup)
	if !written {
		os.Remove(backup) //nolint:errcheck // the file is still the one it is a copy of
		backup = ""
	}
	if err != nil {
		return "", commentsError(err)
	}
	return backup, nil
}

func commentsError(err error) error {
	return problem.Errorf("The explanations in config.yaml can't be updated: %w.", err).
		WithRemedy("Check that the file isn't read-only and that you may write to its folder.")
}

// replaceUnchanged replaces the file at path with text if it still holds
// data. Another program may have changed it meanwhile: the file is then read
// again anyway, so nothing is written. backup is the copy of data.
func replaceUnchanged(path string, data, text []byte, backup string) (written bool, err error) {
	if err := replaceStep("copied", backup); err != nil {
		return false, err
	}
	now, err := os.ReadFile(path)
	if err != nil || string(now) != string(data) {
		return false, err
	}
	if err := writeFile(path, text); err != nil {
		return false, err
	}
	return true, nil
}

// withPresentComments returns data, the contents of a configuration file,
// with the explanations of earlier samples replaced by the present ones; nil
// when there are none, or when data doesn't load. The result has the same
// settings and values as data.
func withPresentComments(data []byte) ([]byte, error) {
	before, err := parse(data)
	if err != nil {
		return nil, nil //nolint:nilerr // Load says so
	}
	doc, err := document(data)
	if err != nil {
		return nil, err
	}
	raw := strings.Split(string(data), "\n") // with the \r of each line
	lines := make(configLines, len(raw))
	for i, line := range raw {
		lines[i] = strings.TrimSuffix(line, "\r")
	}

	var out []string
	done := 0 // the lines of raw that are in out or replaced
	for _, k := range keyNodes(topMapping(doc)) {
		first, last, text := lines.formerExplanation(k)
		if first < done || len(text) == 0 {
			continue
		}
		out = append(out, raw[done:first]...)
		eol := raw[first][len(lines[first]):]
		for _, line := range text {
			out = append(out, strings.Repeat(" ", k.node.Column-1)+strings.TrimSpace(line)+eol)
		}
		done = last
	}
	if done == 0 {
		return nil, nil
	}
	text := []byte(strings.Join(append(out, raw[done:]...), "\n"))

	after, err := parse(text)
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(effective(before), effective(after)) || !slices.Equal(before.MissingKeys, after.MissingKeys) || len(before.RetiredKeys) != len(after.RetiredKeys) {
		return nil, errors.New("the values would change")
	}
	return text, nil
}

// keyNode is a key of a configuration file, with its path ("argon2.time").
type keyNode struct {
	path string
	node *yaml.Node
}

// keyNodes returns the keys of root and of its blocks, in the order of the
// file. Those in flow style ({ … }) are left out: they can share a line.
func keyNodes(root *yaml.Node) []keyNode {
	var out []keyNode
	var walk func(m *yaml.Node, prefix string)
	walk = func(m *yaml.Node, prefix string) {
		if m == nil || m.Kind != yaml.MappingNode || m.Style&yaml.FlowStyle != 0 {
			return
		}
		for i := 0; i+1 < len(m.Content); i += 2 {
			k := m.Content[i]
			out = append(out, keyNode{prefix + k.Value, k})
			if prefix == "" {
				walk(m.Content[i+1], k.Value+".")
			}
		}
	}
	walk(root, "")
	return out
}

// formerExplanation looks in the comment directly above k for the explanation
// an earlier sample had there. It returns the lines it takes, from index first
// up to but without last, and the present explanation; no text when there is
// none, or when the present one is there already.
func (l configLines) formerExplanation(k keyNode) (first, last int, text []string) {
	present := currentSample.comments[k.path]
	n := k.node.Line
	if len(present) == 0 || n > len(l) || !strings.HasPrefix(strings.TrimLeft(l[n-1], ` "'`), k.node.Value) {
		return 0, 0, nil // not ours, or yaml counts lines in another way
	}
	start := l.commentStart(n, k.node.Column-1) - 1
	above := l[start : n-1]
	if indexLines(above, present) >= 0 {
		return 0, 0, nil
	}
	// The longest one: a shorter one can be a part of it.
	var former []string
	at := -1
	for _, s := range releasedSamples() {
		c := s.comments[k.path]
		if len(c) <= len(former) {
			continue
		}
		if i := indexLines(above, c); i >= 0 {
			former, at = c, i
		}
	}
	if at < 0 {
		return 0, 0, nil
	}
	return start + at, start + at + len(former), present
}

// indexLines returns where part begins in lines, -1 when it isn't there as a
// whole. Spaces around a line don't count.
func indexLines(lines, part []string) int {
	same := func(a, b string) bool { return strings.TrimSpace(a) == strings.TrimSpace(b) }
	for i := 0; i+len(part) <= len(lines); i++ {
		if slices.EqualFunc(lines[i:i+len(part)], part, same) {
			return i
		}
	}
	return -1
}
