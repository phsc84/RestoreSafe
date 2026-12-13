package fsx

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/phsc84/restoresafe/internal/problem"
)

// ValidateSourceDirectory checks that resolved is an accessible, readable directory.
// The messages don't name it: they show next to the folder's name and path.
func ValidateSourceDirectory(resolved string) error {
	info, err := os.Stat(resolved)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return problem.New("The folder doesn't exist.").WithCause(err).WithRemedy("Connect its drive, or correct the path under source_directories in config.yaml.")
		}
		return problem.New("The folder can't be opened: " + problem.Reason(err) + ".").WithCause(err).WithRemedy("Check that its drive is connected and that you may read it.")
	}
	if !info.IsDir() {
		return problem.New("This is a file, not a folder.").WithRemedy("Put the folder it is in under source_directories in config.yaml.")
	}
	if _, err := os.ReadDir(resolved); err != nil {
		return problem.New("The folder can't be read: " + problem.Reason(err) + ".").WithCause(err).WithRemedy("Check that you may read it.")
	}
	return nil
}

// DirectorySizeBytes returns the total size of regular files under root.
// Symlinks are skipped to avoid traversing external locations.
func DirectorySizeBytes(root string) (int64, error) {
	var total int64

	info, err := os.Stat(root)
	if err != nil {
		return 0, err
	}
	if !info.IsDir() {
		return 0, problem.Errorf("%s is a file, not a folder.", problem.Path(root)).WithRemedy("Put only folders under source_directories in config.yaml.")
	}

	err = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}

		fileInfo, err := d.Info()
		if err != nil {
			return err
		}
		total += fileInfo.Size()
		return nil
	})
	if err != nil {
		return total, err
	}

	return total, nil
}
