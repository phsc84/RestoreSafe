package view

import (
	"fmt"
	"path/filepath"
)

// ConfigEditor are the texts of the window that edits the configuration file
// (GUI spec 10.3).
type ConfigEditor struct {
	Title string
	// Above stands over the text, Name is what screen readers say for it.
	Above, Name string
	// Open opens the file in another program; Check, Save and Cancel are
	// the other buttons.
	Open, Check, Save, Cancel string
}

// ConfigEditorOf returns the texts of the window for the file at configPath.
func ConfigEditorOf(configPath string) ConfigEditor {
	name := filepath.Base(configPath)
	return ConfigEditor{
		Title: fmt.Sprintf(editorTitle, name),
		Above: editorAbove,
		Name:  name,
		Open:  buttonOpenLog,
		Check: buttonCheckConfig, Save: buttonSaveConfig, Cancel: buttonCancelEdit,
	}
}

// EditorMessage is a line under the text of the configuration editor.
type EditorMessage struct {
	Text  string
	Tone  Tone
	Glyph Glyph
}

// ConfigCorrect says that Check found nothing wrong.
func ConfigCorrect() EditorMessage {
	return EditorMessage{Text: editorCorrect, Tone: ToneSuccess, Glyph: GlyphCheck}
}

// ConfigNotSaved says what is wrong with the text, or why it wasn't saved.
func ConfigNotSaved(err error) EditorMessage {
	return EditorMessage{Text: errorText(err) + " " + editorNothingSaved, Tone: ToneError, Glyph: GlyphError}
}

// NotInText says that Find found nothing.
func NotInText(what string) EditorMessage {
	return EditorMessage{Text: fmt.Sprintf(editorNotFound, what), Tone: ToneNeutral, Glyph: GlyphInfo}
}

// DiscardChanges asks before the editor closes with changes.
func DiscardChanges() Confirm {
	return Confirm{Instruction: discardInstruction, Content: discardContent, Yes: buttonDiscard, No: buttonKeepEditing}
}

// ConfigNotEditable says why the file at configPath can't be edited in the
// app, and offers another program.
func ConfigNotEditable(configPath string, err error) Confirm {
	return Confirm{
		Instruction: fmt.Sprintf(notEditableInstruction, filepath.Base(configPath)),
		Content:     errorText(err),
		Yes:         buttonOpenLog,
		No:          buttonCancelEdit,
	}
}
