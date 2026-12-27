package view

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/phsc84/restoresafe/internal/config"
)

// ConfigNotice is the dialog at start and after Reload that names the
// settings the configuration file lacks and the ones it has that
// RestoreSafe no longer uses (GUI spec ST-10).
type ConfigNotice struct {
	Instruction, Content string
	// Update brings the file up to date; Later, the default for nothing,
	// keeps it as it is until the next start.
	Update, Later string
}

// ConfigNoticeOf returns the dialog for the configuration loaded from
// configPath, nil when the file has every setting and no retired one.
func ConfigNoticeOf(cfg *config.Config, configPath string) *ConfigNotice {
	if len(cfg.MissingKeys) == 0 && len(cfg.RetiredKeys) == 0 {
		return nil
	}
	name := filepath.Base(configPath)
	var paras []string
	if len(cfg.RetiredKeys) > 0 {
		keys := make([]string, len(cfg.RetiredKeys))
		for i, r := range cfg.RetiredKeys {
			keys[i] = r.String()
		}
		paras = append(paras, bulletList(retiredHeading, keys))
	}
	if len(cfg.MissingKeys) > 0 {
		paras = append(paras, bulletList(missingHeading, cfg.MissingKeys))
	}
	paras = append(paras, updateDoes)
	return &ConfigNotice{
		Instruction: fmt.Sprintf(updateInstruction, name),
		Content:     strings.Join(paras, "\n\n"),
		Update:      fmt.Sprintf(buttonUpdateConfig, name),
		Later:       buttonNotNow,
	}
}

// bulletList is a heading with one bullet per line.
func bulletList(heading string, lines []string) string {
	return heading + "\n" + bullet + strings.Join(lines, "\n"+bullet)
}

// UpdateResult is the message after the file was brought up to date: what
// changed, what the user may have to do, and where the copy of the previous
// file is (GUI spec ST-10).
type UpdateResult struct {
	Instruction, Content string
	// Warning is set when a setting was removed: that can need an action.
	Warning bool
	// Edit opens the file in the editor; OK is the default.
	Edit, OK string
}

// ConfigUpdated returns the message about done, the update of the file at
// configPath that is now loaded as cfg.
func ConfigUpdated(configPath string, done config.Updated, cfg *config.Config) UpdateResult {
	name := filepath.Base(configPath)
	var paras []string
	section := func(heading string, lines []string) {
		if len(lines) > 0 {
			paras = append(paras, bulletList(heading, lines))
		}
	}
	var removed, added, raised []string
	for _, r := range done.Retired {
		removed = append(removed, r.Key+": "+retiredTexts[r.Key])
	}
	for _, key := range done.Missing {
		line := key
		switch value := strings.Trim(config.DefaultOf(key), `"`); value {
		case "": // a block: each of its settings has a default
		case "[]":
			line += fmt.Sprintf(addedDefault, addedNone)
		default:
			line += fmt.Sprintf(addedDefault, value)
		}
		added = append(added, line+": "+settingTexts[key])
	}
	for _, r := range cfg.RaisedDefaults() {
		raised = append(raised, fmt.Sprintf(raisedLine, r.Key, r.Now, r.Used, raisedTexts[r.Key]))
	}
	section(removedHeading, removed)
	section(addedHeading, added)
	section(raisedHeading, raised)
	paras = append(paras, fmt.Sprintf(updatedCopy, filepath.Base(done.Copy)))
	return UpdateResult{
		Instruction: fmt.Sprintf(updatedInstruction, name),
		Content:     strings.Join(paras, "\n\n"),
		Warning:     len(removed) > 0,
		Edit:        fmt.Sprintf(buttonEditNamed, name),
		OK:          buttonOK,
	}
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
