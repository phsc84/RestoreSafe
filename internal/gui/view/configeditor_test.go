package view

import (
	"strings"
	"testing"

	"github.com/phsc84/restoresafe/internal/config"
	"github.com/phsc84/restoresafe/internal/problem"
)

func TestConfigEditorTexts(t *testing.T) {
	t.Parallel()
	const path = `C:\Tools\private.yaml`
	v := ConfigEditorOf(path)
	if v.Title != "Edit private.yaml" || v.Name != "private.yaml" || v.Above == "" {
		t.Errorf("%+v", v)
	}
	m := ConfigNotSaved(config.CheckText("source_directories: [\"C:/Data\"]\nbackup_directory: \"C:/B\"\nretention: 3\n"))
	if m.Tone != ToneError || !strings.Contains(m.Text, "'retention' (line 3)") || !strings.Contains(m.Text, "Check the spelling") || !strings.HasSuffix(m.Text, " Nothing was saved.") {
		t.Errorf("%+v", m)
	}
	if m := ConfigCorrect(); m.Tone != ToneSuccess || !strings.Contains(m.Text, "isn't saved yet") {
		t.Errorf("%+v", m)
	}
	if m := NotInText("100 %"); !strings.Contains(m.Text, "“100 %”") {
		t.Errorf("%+v", m)
	}
	if c := DiscardChanges(); c.Yes == "" || c.No == "" || c.Instruction == "" {
		t.Errorf("%+v", c)
	}
	c := ConfigNotEditable(path, problem.New("config.yaml isn't a text in UTF-8.").WithRemedy("Open it in another editor."))
	if !strings.HasPrefix(c.Instruction, "private.yaml ") || !strings.Contains(c.Content, "another editor") || c.Yes == "" || c.No == "" {
		t.Errorf("%+v", c)
	}
}
