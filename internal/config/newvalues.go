package config

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// NewValue is a setting whose recommended value has changed: the file still
// has Used, the one of an earlier config-SAMPLE.yaml, probably copied from
// there and not chosen; the present one has Now.
type NewValue struct {
	Key, Used, Now string
}

// changedValue says what happens to a file that has a former value of a
// setting.
type changedValue struct {
	// offered is set when Update writes the present value.
	offered bool
	// with is another setting: this one counts only when the file has a
	// former value of that one too. "" for none.
	with string
}

// changedValues has an entry for each setting whose value in
// config-SAMPLE.yaml has changed since a release.
var changedValues = map[string]changedValue{
	// 3 is still a good choice, and with 0 the backup disk would fill up.
	"retention_keep": {},
	// 512 MiB is too weak for new keys (KDF spec 5.1).
	"argon2.memory_mb": {offered: true},
	// Fewer passes are enough only with the new memory. Without this, a file
	// with the new memory and 3 passes would get weaker.
	"argon2.time": {offered: true, with: "argon2.memory_mb"},
}

// keepMark is the beginning of a comment behind a value: the user has chosen
// it, whatever later versions recommend.
const keepMark = "# keep"

// newValues lists the settings of root with a former value that Update
// replaces, in the order of settings. lines are those of root.
func newValues(root *yaml.Node, lines []string) []NewValue {
	var out []NewValue
	for _, s := range settings {
		rule := changedValues[s.key]
		if !rule.offered || !hasFormerValue(root, lines, s.key) || rule.with != "" && !hasFormerValue(root, lines, rule.with) {
			continue
		}
		_, v := lookupPath(root, s.key)
		out = append(out, NewValue{Key: s.key, Used: v.Value, Now: s.value})
	}
	return out
}

// hasFormerValue reports whether root has the value of an earlier sample for
// key, and not the present one. Only a plain value counts, without quotes, tag
// or anchor: another way of writing it was the user's. So was one with the
// keepMark behind it.
func hasFormerValue(root *yaml.Node, lines []string, key string) bool {
	_, v := lookupPath(root, key)
	if v == nil || v.Kind != yaml.ScalarNode || v.Style != 0 || v.Anchor != "" || v.Value == currentSample.value(key) {
		return false
	}
	if _, rest, err := around(lines, v); err == nil && strings.HasPrefix(rest[commentStart(rest):], keepMark) {
		return false
	}
	return slices.ContainsFunc(releasedSamples(), func(s sample) bool { return s.value(key) == v.Value })
}

// lookupPath returns the key and value nodes of a setting by its path; nil
// when root doesn't have it.
func lookupPath(root *yaml.Node, path string) (k, v *yaml.Node) {
	block, child, nested := strings.Cut(path, ".")
	if !nested {
		return lookup(root, path)
	}
	_, m := lookup(root, block)
	return lookup(m, child)
}

// withNewValues returns lines, those of root, with the values replaced, or with
// the keepMark behind them if keep is set. What else is on their lines stays,
// such as a comment.
func withNewValues(root *yaml.Node, lines []string, values []NewValue, keep bool) ([]string, error) {
	type place struct {
		NewValue
		node *yaml.Node
	}
	var places []place
	for _, n := range values {
		_, v := lookupPath(root, n.Key)
		places = append(places, place{n, v})
	}
	// From the end, as two in flow style can share a line.
	slices.SortFunc(places, func(a, b place) int { return cmp.Compare(b.node.Column, a.node.Column) })
	lines = slices.Clone(lines)
	for _, p := range places {
		before, rest, err := around(lines, p.node)
		if err != nil {
			return nil, err
		}
		value := p.Now
		if keep {
			value = p.Used
			if i := commentStart(rest); !strings.HasPrefix(rest[i:], keepMark) {
				comment := rest[i:]
				if comment != "" {
					comment = " " + comment
				}
				rest = strings.TrimRight(rest[:i], " \t") + " " + keepMark + comment
			}
		}
		lines[p.node.Line-1] = before + value + rest
	}
	return lines, nil
}

// around returns what is before and behind the plain value v on its line.
func around(lines []string, v *yaml.Node) (before, rest string, err error) {
	if v.Line > len(lines) {
		return "", "", errLines
	}
	line := []rune(lines[v.Line-1])
	at := min(v.Column-1, len(line))
	rest, ok := strings.CutPrefix(string(line[at:]), v.Value)
	if !ok {
		return "", "", errLines
	}
	return string(line[:at]), rest, nil
}

// commentStart returns where the comment begins in the rest of a line, its
// length without one: at a # behind a space and not inside quotes.
func commentStart(rest string) int {
	var quote rune
	for i, c := range rest {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '#' && i > 0 && (rest[i-1] == ' ' || rest[i-1] == '\t'):
			return i
		}
	}
	return len(rest)
}

// errLines is when yaml counts the lines or columns of a file in another way,
// which takes characters that don't belong into a config.yaml.
var errLines = errors.New("its lines can't be told apart")

// with returns c with the values replaced, as Load reads them.
func (c Config) with(values []NewValue) (Config, error) {
	for _, n := range values {
		text := n.Key + ": " + n.Now
		if block, child, nested := strings.Cut(n.Key, "."); nested {
			text = fmt.Sprintf("%s: {%s: %s}", block, child, n.Now)
		}
		if err := yaml.Load([]byte(text), &c); err != nil {
			return c, err
		}
	}
	return c, nil
}
