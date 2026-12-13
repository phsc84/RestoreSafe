//go:build windows

package fsx

import (
	"github.com/phsc84/restoresafe/internal/problem"

	"golang.org/x/sys/windows"
)

// QueryFreeSpaceBytes returns available free bytes for the filesystem containing path.
func QueryFreeSpaceBytes(path string) (uint64, error) {
	free, _, err := QueryDiskSpace(path)
	return free, err
}

// QueryDiskSpace returns the free bytes available to this user and the total
// size of the filesystem containing path.
func QueryDiskSpace(path string) (free, total uint64, err error) {
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, 0, problem.Errorf("Windows doesn't allow the path %s.", problem.Path(path)).WithCause(err)
	}

	var totalNumberOfFreeBytes uint64
	err = windows.GetDiskFreeSpaceEx(pathPtr, &free, &total, &totalNumberOfFreeBytes)
	if err != nil {
		return 0, 0, problem.Errorf("The free space of %s can't be read: %w.", problem.Path(path), err).WithRemedy("Check that the drive is connected and that you may read it.")
	}
	return free, total, nil
}
