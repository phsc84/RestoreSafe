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

// newValues lists the settings of root with a former value that Update
// replaces, in the order of settings.
func newValues(root *yaml.Node) []NewValue {
	var out []NewValue
	for _, s := range settings {
		rule := changedValues[s.key]
		if !rule.offered || !hasFormerValue(root, s.key) || rule.with != "" && !hasFormerValue(root, rule.with) {
			continue
		}
		_, v := lookupPath(root, s.key)
		out = append(out, NewValue{Key: s.key, Used: v.Value, Now: s.value})
	}
	return out
}

// hasFormerValue reports whether root has the value of an earlier sample for
// key, and not the present one. Only a plain value counts, without quotes, tag
// or anchor: another way of writing it was the user's.
func hasFormerValue(root *yaml.Node, key string) bool {
	_, v := lookupPath(root, key)
	if v == nil || v.Kind != yaml.ScalarNode || v.Style != 0 || v.Anchor != "" || v.Value == currentSample.value(key) {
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

// withNewValues returns lines, those of root, with the values replaced. What
// else is on their lines stays, such as a comment.
func withNewValues(root *yaml.Node, lines []string, values []NewValue) ([]string, error) {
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
		if p.node.Line > len(lines) {
			return nil, errLines
		}
		line := []rune(lines[p.node.Line-1])
		at := min(p.node.Column-1, len(line))
		rest, ok := strings.CutPrefix(string(line[at:]), p.Used)
		if !ok {
			return nil, errLines
		}
		lines[p.node.Line-1] = string(line[:at]) + p.Now + rest
	}
	return lines, nil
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
