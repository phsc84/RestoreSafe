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
	Title string
	// Hints explain each setting that is out of date.
	Hints []HintSection
	// Question stands over Choices.
	Question string
	Choices  []Choice
}

// Choice is an answer, with what it does.
type Choice struct {
	Kind       ChoiceKind
	Name, Text string
}

// ChoiceKind is what an answer does: Update brings the file up to date; Keep
// does too, but marks the former recommended values as the user's; Edit opens
// the file in the editor and changes nothing; Later keeps it as it is until
// the next start.
type ChoiceKind int

// The answers.
const (
	ChoiceUpdate ChoiceKind = iota
	ChoiceKeep
	ChoiceEdit
	ChoiceLater
)

// HintSection are the settings of one kind, under a heading with an icon.
type HintSection struct {
	Heading string
	Tone    Tone
	Glyph   Glyph
	Hints   []Hint
}

// Hint names a setting, with its line or its default, and explains it.
type Hint struct{ Setting, Text string }

// ConfigNoticeOf returns the notice for the configuration loaded from
// configPath, nil when nothing in the file is out of date.
func ConfigNoticeOf(cfg *config.Config, configPath string) *ConfigNotice {
	others := len(cfg.MissingKeys) > 0 || len(cfg.RetiredKeys) > 0
	if !others && len(cfg.NewValues) == 0 {
		return nil
	}
	choices := []Choice{{ChoiceUpdate, choiceUpdate, choiceUpdateDoes}}
	if len(cfg.NewValues) > 0 {
		does := choiceKeepDoes
		if others {
			does = choiceKeepDoesMore
		}
		choices = append(choices, Choice{ChoiceKeep, choiceKeep, does})
	}
	choices = append(choices, Choice{ChoiceEdit, choiceEdit, choiceEditDoes}, Choice{ChoiceLater, choiceLater, choiceLaterDoes})
	return &ConfigNotice{
		Title:    fmt.Sprintf(noticeTitle, filepath.Base(configPath)),
		Hints:    configHints(cfg),
		Question: noticeQuestion,
		Choices:  choices,
	}
}

// configHints explains the retired settings of the file, the missing ones,
// and those whose recommended value has changed, in this order. Those the user
// should think about are in the warning tone.
func configHints(cfg *config.Config) []HintSection {
	var retired, missing, changed []Hint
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
	for _, n := range cfg.NewValues {
		changed = append(changed, Hint{Setting: n.Key, Text: fmt.Sprintf(changedLine, n.Now, n.Used) + " " + changedTexts[n.Key]})
	}
	var out []HintSection
	for _, s := range []HintSection{
		{retiredHeading, ToneWarning, GlyphWarning, retired},
		{missingHeading, ToneInfo, GlyphInfo, missing},
		{changedHeading, ToneWarning, GlyphUp, changed},
	} {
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

// CommentsUpdated is the line on the Settings page after the explanations in
// the configuration file were brought up to date.
func CommentsUpdated(copyPath string) string {
	return fmt.Sprintf(commentsCopy, filepath.Base(copyPath))
}

// CommentsNotUpdated is the line on the Settings page when they couldn't be.
func CommentsNotUpdated(err error) string {
	return fmt.Sprintf(commentsNotUpdated, errorText(err))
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
