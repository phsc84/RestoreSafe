package job

import (
	"os"
	"path/filepath"
)

// DeleteParts removes the part files of a backup set in their order and
// returns the base names of the files it deleted; one that is gone already
// is left out. It stops at the first that can't be deleted: retention and a
// deletion by hand (core spec 9, 9.1) then attempt nothing more of its chain.
func DeleteParts(parts []string) ([]string, error) {
	var removed []string
	for _, part := range parts {
		if err := os.Remove(part); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return removed, err
		}
		removed = append(removed, filepath.Base(part))
	}
	return removed, nil
}
