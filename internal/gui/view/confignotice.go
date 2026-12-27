package view

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/phsc84/restoresafe/internal/config"
)

// ConfigNotice is about the settings the configuration file lacks and the
// ones it has that RestoreSafe no longer uses (GUI spec ST-10): a dialog at
// start and after each reading of the file, and the explanations beside the
// text in the configuration editor.
type ConfigNotice struct {
	// Hints explain each setting; Content is the same as one text, with what
	// the buttons do.
	Hints                []HintSection
	Instruction, Content string
	// Warning is set when the file has a setting that is no longer used:
	// that can need an action.
	Warning bool
	// Update brings the file up to date; Edit opens it in the editor and
	// changes nothing; Later keeps it as it is until the next start.
	Update, Edit, Later string
}

// HintSection are the settings of one kind, under a heading.
type HintSection struct {
	Heading string
	Hints   []Hint
}

// Hint names a setting, with its line or its default, and explains it.
type Hint struct{ Setting, Text string }

// ConfigNoticeOf returns the notice for the configuration loaded from
// configPath, nil when the file has every setting and no retired one.
func ConfigNoticeOf(cfg *config.Config, configPath string) *ConfigNotice {
	if len(cfg.MissingKeys) == 0 && len(cfg.RetiredKeys) == 0 {
		return nil
	}
	n := &ConfigNotice{
		Instruction: fmt.Sprintf(updateInstruction, filepath.Base(configPath)),
		Hints:       configHints(cfg),
		Warning:     len(cfg.RetiredKeys) > 0,
		Update:      buttonUpdate,
		Edit:        buttonEdit,
		Later:       buttonNotNow,
	}
	var paras []string
	for _, s := range n.Hints {
		lines := []string{s.Heading}
		for _, h := range s.Hints {
			lines = append(lines, bullet+h.Setting+": "+h.Text)
		}
		paras = append(paras, strings.Join(lines, "\n"))
	}
	n.Content = strings.Join(append(paras, updateDoes), "\n\n")
	return n
}

// configHints explains the retired settings of the file, the missing ones,
// and those whose recommended value was raised, in this order.
func configHints(cfg *config.Config) []HintSection {
	var retired, missing, raised []Hint
	for _, r := range cfg.RetiredKeys {
		retired = append(retired, Hint{Setting: r.String(), Text: retiredTexts[r.Key]})
	}
	for _, key := range cfg.MissingKeys {
		name := key
		switch value := strings.Trim(config.DefaultOf(key), `"`); value {
		case "": // a block: each of its settings has a default
		case "[]":
			name += fmt.Sprintf(missingDefault, missingNone)
		default:
			name += fmt.Sprintf(missingDefault, value)
		}
		missing = append(missing, Hint{Setting: name, Text: settingTexts[key]})
	}
	for _, r := range cfg.RaisedDefaults() {
		raised = append(raised, Hint{Setting: r.Key, Text: fmt.Sprintf(raisedLine, r.Now, r.Used) + " " + raisedTexts[r.Key]})
	}
	var out []HintSection
	for _, s := range []HintSection{{retiredHeading, retired}, {missingHeading, missing}, {raisedHeading, raised}} {
		if len(s.Hints) > 0 {
			out = append(out, s)
		}
	}
	return out
}

// ConfigUpdated is the line on the Settings page after an update of the
// configuration file: where the copy of the previous file is.
func ConfigUpdated(copyPath string) string {
	return fmt.Sprintf(updatedCopy, filepath.Base(copyPath))
}

// ConfigNotUpdated is the message when the file couldn't be brought up to
// date; the configuration stays in use as it is.
func ConfigNotUpdated(configPath string, err error) Confirm {
	return Confirm{
		Instruction: fmt.Sprintf(notUpdatedInstruction, filepath.Base(configPath)),
		Content:     errorText(err) + "\n\n" + notUpdatedLine,
		Yes:         buttonOK,
	}
}
