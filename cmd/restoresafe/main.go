// Command RestoreSafe starts the RestoreSafe window. The optional argument
// -config=<absolute path> selects a configuration other than config.yaml
// next to the executable.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/phsc84/restoresafe/internal/config"
	"github.com/phsc84/restoresafe/internal/gui"
	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/problem"

	"golang.org/x/sys/windows"
)

func main() {
	// Load DLLs from System32 only: RestoreSafe is a portable exe, often run
	// from a download or USB folder, where a planted DLL must never be loaded
	// (refactoring 2.0 RF-52). Windows 8 and later have the call.
	windows.SetDefaultDllDirectories(windows.LOAD_LIBRARY_SEARCH_SYSTEM32) //nolint:errcheck // nothing safer to fall back to
	exePath, err := os.Executable()
	if err != nil {
		gui.ShowError("Start failed", problem.Format("RestoreSafe can't find its own folder: %v.", err))
		os.Exit(1)
	}
	exeDir := filepath.Dir(exePath)
	if err := os.Chdir(exeDir); err != nil {
		gui.ShowError("Start failed", problem.Format("RestoreSafe can't open its own folder: %v.", err))
		os.Exit(1)
	}

	configPath, err := configPathFromArgs(os.Args[1:], exeDir)
	if err != nil {
		gui.ShowError("Invalid argument", view.ErrorText(err))
		os.Exit(1)
	}

	// A file that doesn't load is left alone; Load says why.
	commentsCopy, commentsErr := config.UpdateComments(configPath, time.Now())
	cfg, err := config.Load(configPath)
	if err != nil {
		gui.ShowError("Configuration error", fmt.Sprintf("%s\n\n%s", problem.Path(configPath), view.ErrorText(err)))
		os.Exit(1)
	}

	if err := gui.Run(gui.Options{ExeDir: exeDir, ConfigPath: configPath, Config: cfg, CommentsCopy: commentsCopy, CommentsErr: commentsErr}); err != nil {
		gui.ShowError("RestoreSafe can't start", view.ErrorText(err))
		os.Exit(1)
	}
}

// configPathFromArgs returns the configuration path: config.yaml next to the
// executable, or the absolute path of -config=<path>.
func configPathFromArgs(args []string, exeDir string) (string, error) {
	configPath := filepath.Join(exeDir, "config.yaml")
	for _, arg := range args {
		switch {
		case arg == "-config" || arg == "--config":
			return "", problem.New("-config needs the path after an equals sign.").WithRemedy("Start RestoreSafe with -config=<full path of config.yaml>.")
		case strings.HasPrefix(arg, "-config=") || strings.HasPrefix(arg, "--config="):
			idx := strings.IndexByte(arg, '=')
			flag, value := arg[:idx], strings.TrimSpace(arg[idx+1:])
			if value == "" || !filepath.IsAbs(value) {
				return "", problem.Errorf("%s needs a full path.", flag).WithRemedy(fmt.Sprintf("Start RestoreSafe with %s=<full path of config.yaml>.", flag))
			}
			configPath = filepath.Clean(value)
		}
	}
	return configPath, nil
}
