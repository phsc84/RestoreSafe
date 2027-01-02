package config

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	restoresafe "github.com/phsc84/restoresafe"

	"go.yaml.in/yaml/v4"
)

// setting is a config.yaml key that has a default: its path ("argon2.time"
// for a key of a block) and the default as YAML.
type setting struct {
	key, value string
}

// sample is what a config-SAMPLE.yaml says.
type sample struct {
	// settings are the keys with a default, in the order of the file.
	settings []setting
	// comments are the comment lines directly above each key, by key path
	// and as they are in the file; also those of blocks and required keys.
	comments map[string][]string
}

// value returns the value of a setting as YAML, "" for a block or a key the
// sample doesn't have.
func (s sample) value(key string) string {
	for _, set := range s.settings {
		if set.key == key {
			return set.value
		}
	}
	return ""
}

// currentSample is config-SAMPLE.yaml of this version: the one source of the
// default values and the explanations. A test keeps its values equal to what
// Load uses for a missing key.
var currentSample = mustSample(restoresafe.ConfigSample)

func mustSample(data []byte) sample {
	s, err := readSample(data)
	if err != nil {
		panic(err) // the file is embedded, so a test would have failed
	}
	return s
}

// readSample reads data, the contents of a config-SAMPLE.yaml.
func readSample(data []byte) (sample, error) {
	var doc yaml.Node
	if err := yaml.Load(data, &doc); err != nil {
		return sample{}, fmt.Errorf("config-SAMPLE.yaml is invalid: %w", err)
	}
	root := topMapping(&doc)
	if root == nil {
		return sample{}, errors.New("config-SAMPLE.yaml is invalid: its top level isn't a mapping")
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	s := sample{comments: make(map[string][]string)}
	add := func(key string, k *yaml.Node, hasDefault bool) error {
		i := k.Line - 1 // the key's index in lines
		start := i
		for start > 0 && strings.HasPrefix(strings.TrimSpace(lines[start-1]), "#") {
			start--
		}
		s.comments[key] = lines[start:i]
		if !hasDefault {
			return nil
		}
		_, value, _ := strings.Cut(lines[i], ":")
		if value = strings.TrimSpace(value); value == "" {
			return fmt.Errorf("config-SAMPLE.yaml is invalid: %s has no value on its line", key)
		}
		s.settings = append(s.settings, setting{key, value})
		return nil
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i], root.Content[i+1]
		block := v.Kind == yaml.MappingNode
		if err := add(k.Value, k, !block && !slices.Contains(requiredKeys, k.Value)); err != nil {
			return sample{}, err
		}
		if !block {
			continue
		}
		for j := 0; j+1 < len(v.Content); j += 2 {
			if err := add(k.Value+"."+v.Content[j].Value, v.Content[j], true); err != nil {
				return sample{}, err
			}
		}
	}
	return s, nil
}
