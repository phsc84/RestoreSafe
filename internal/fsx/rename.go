package fsx

import "golang.org/x/sys/windows"

// RenameNoReplace renames the file or folder from to to, on the same volume,
// and fails when to exists: unlike os.Rename, it never replaces anything
// (MoveFileW without MOVEFILE_REPLACE_EXISTING).
func RenameNoReplace(from, to string) error {
	f, err := windows.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	t, err := windows.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	return windows.MoveFile(f, t)
}
