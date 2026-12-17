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

// FileSystemName returns the name of the file system that holds path, as
// Windows reports it: "NTFS", "ReFS", "FAT32", "exFAT", or that of a network
// share's server. path must exist.
func FileSystemName(path string) (string, error) {
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return "", problem.Errorf("Windows doesn't allow the path %s.", problem.Path(path)).WithCause(err)
	}
	root := make([]uint16, windows.MAX_PATH+1)
	if err := windows.GetVolumePathName(pathPtr, &root[0], uint32(len(root))); err != nil {
		return "", problem.Errorf("The drive of %s can't be read: %w.", problem.Path(path), err)
	}
	name := make([]uint16, windows.MAX_PATH+1)
	if err := windows.GetVolumeInformation(&root[0], nil, 0, nil, nil, nil, &name[0], uint32(len(name))); err != nil {
		return "", problem.Errorf("The drive of %s can't be read: %w.", problem.Path(path), err)
	}
	return windows.UTF16ToString(name), nil
}
