package plan

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/fsx"
	"github.com/phsc84/restoresafe/internal/problem"
)

// Source is one configured source directory, resolved and checked.
type Source struct {
	// Resolved is the absolute path.
	Resolved       string
	normalizedPath string // cached result of fsx.NormalizePathKey(Resolved)
	// BackupName is the directory name in the backup file names, with an
	// alias when several sources share a base name. ResolveSources always
	// sets it.
	BackupName string
	// Warning is set for an identical duplicate of an earlier source.
	Warning string
	// Skip is set for an identical duplicate; it is not backed up again.
	Skip bool
	// Note says how the folder overlaps another one (core spec 6.4.2): the
	// backup directory inside it is left out, or it lies inside another
	// source and is backed up there too. Information, not a problem.
	Note string
	// Nested is set when it lies inside another source (SOURCE_NESTED).
	Nested bool
	// Err is set when the directory cannot be backed up.
	Err error
}

// ResolveSources resolves the configured source directories (relative paths
// against exeDir), checks them, marks identical duplicates, notes how they
// overlap each other and backupDir, and assigns the backup names. Paths are
// compared as Windows resolves them, through junctions and without regard to
// case (core spec 6.4.2); backupDir "" skips its checks.
func ResolveSources(sourceDirectories []string, exeDir, backupDir string) []Source {
	result := make([]Source, 0, len(sourceDirectories))
	final := make([]string, 0, len(sourceDirectories))
	for _, src := range sourceDirectories {
		resolved := fsx.ResolveDir(src, exeDir)
		status := Source{Resolved: resolved}
		status.Err = fsx.ValidateSourceDirectory(resolved)
		f := resolved
		if status.Err == nil {
			f = fsx.FinalPath(resolved)
		}
		status.normalizedPath = fsx.NormalizePathKey(f)
		result = append(result, status)
		final = append(final, f)
	}
	markIdenticalSourceDuplicates(result)
	noteOverlaps(result, final, backupDir)
	assignSourceBackupNames(result)
	return result
}

func markIdenticalSourceDuplicates(sources []Source) {
	seenByPath := make(map[string]int)
	for i := range sources {
		if sources[i].Err != nil {
			continue
		}

		pathKey := sources[i].normalizedPath
		if firstIndex, exists := seenByPath[pathKey]; exists {
			sources[i].Skip = true
			sources[i].Warning = fmt.Sprintf(fsx.SourceDuplicateWarningFmt, sources[firstIndex].Resolved)
			continue
		}

		seenByPath[pathKey] = i
	}
}

// noteOverlaps checks the sources that can be backed up against the backup
// directory and each other (core spec 6.4.2): a source inside the backup
// directory would back up the backups and is refused; the backup directory
// inside a source is left out of it; a source inside another is backed up
// twice. final are the final paths of sources.
func noteOverlaps(sources []Source, final []string, backupDir string) {
	backupFinal := ""
	if backupDir != "" {
		backupFinal = fsx.FinalPath(backupDir)
	}
	for i := range sources {
		s := &sources[i]
		if s.Err != nil || s.Skip {
			continue
		}
		if backupFinal != "" && fsx.IsWithin(final[i], backupFinal) {
			s.Err = problem.Errorf("The folder lies inside the backup directory %s: its backup would hold the backups.", problem.Path(backupDir)).WithRemedy("Remove it from source_directories in config.yaml, or choose another backup_directory.")
			continue
		}
		if backupFinal != "" && fsx.IsWithin(backupFinal, final[i]) {
			s.Note = fmt.Sprintf(backupDirInsideNote, problem.Path(backupDir))
		}
	}
	for i := range sources {
		s := &sources[i]
		if s.Err != nil || s.Skip {
			continue
		}
		for j, outer := range sources {
			if j == i || outer.Err != nil || outer.Skip || s.normalizedPath == outer.normalizedPath || !fsx.IsWithin(final[i], final[j]) {
				continue
			}
			s.Nested = true
			note := fmt.Sprintf(nestedNote, problem.Path(outer.Resolved))
			if s.Note != "" {
				note = s.Note + "; " + note
			}
			s.Note = note
			break
		}
	}
}

// The notes of noteOverlaps.
const (
	backupDirInsideNote = "the backup directory %s inside it is left out"
	nestedNote          = "it lies inside %s and is backed up there too"
)

func assignSourceBackupNames(sources []Source) {
	grouped := groupSourcesByBasename(sources)
	assignNamesByGroup(sources, grouped)
	fillMissingBackupNames(sources)
}

// groupSourcesByBasename maps each unique base directory name, in lower case, to the indices of valid (non-error, non-skipped) sources that share it.
// Windows takes "[Data]_…" and "[data]_…" as the same file, so names that differ only in case are the same name.
func groupSourcesByBasename(sources []Source) map[string][]int {
	grouped := make(map[string][]int)
	for i, source := range sources {
		if source.Err != nil || source.Skip {
			continue
		}
		key := strings.ToLower(naming.DirectoryBaseName(source.Resolved))
		grouped[key] = append(grouped[key], i)
	}
	return grouped
}

// assignNamesByGroup assigns BackupNames from the grouped index map.
// Unique base names are used directly; duplicate base names get a path-alias suffix.
// Alias collisions mark both sources with an error.
func assignNamesByGroup(sources []Source, grouped map[string][]int) {
	for _, indices := range grouped {
		if len(indices) == 1 {
			sources[indices[0]].BackupName = naming.DirectoryBaseName(sources[indices[0]].Resolved)
			continue
		}

		aliasOwners := make(map[string]int)
		for _, index := range indices {
			pathAlias := sourceAliasFromFullPath(sources[index].Resolved)
			backupName := fmt.Sprintf("%s__from__%s", naming.DirectoryBaseName(sources[index].Resolved), pathAlias)
			sources[index].BackupName = backupName

			if ownerIndex, exists := aliasOwners[strings.ToLower(backupName)]; exists {
				ownerPath := sources[ownerIndex].Resolved
				currentPath := sources[index].Resolved
				err := problem.Errorf("%s and %s would both be backed up as %s.", problem.Path(ownerPath), problem.Path(currentPath), backupName).WithRemedy("Rename one of the two folders.")
				sources[ownerIndex].Err = err
				sources[index].Err = err
				continue
			}

			aliasOwners[strings.ToLower(backupName)] = index
		}
	}
}

// fillMissingBackupNames ensures every source has a BackupName set.
// Skipped sources inherit the name of their non-skipped counterpart; others fall back to base directory name.
func fillMissingBackupNames(sources []Source) {
	nameByPath := make(map[string]string)
	for i := range sources {
		if sources[i].Err != nil || sources[i].Skip {
			continue
		}
		if sources[i].BackupName == "" {
			sources[i].BackupName = naming.DirectoryBaseName(sources[i].Resolved)
		}
		nameByPath[sources[i].normalizedPath] = sources[i].BackupName
	}

	for i := range sources {
		if sources[i].BackupName != "" {
			continue
		}
		if sources[i].Skip {
			if name, exists := nameByPath[sources[i].normalizedPath]; exists {
				sources[i].BackupName = name
				continue
			}
		}
		sources[i].BackupName = naming.DirectoryBaseName(sources[i].Resolved)
	}
}

func sourceAliasFromFullPath(path string) string {
	parts := pathHintParts(path)
	return aliasFromParts(parts)
}

func pathHintParts(path string) []string {
	cleaned := filepath.Clean(path)
	volumeName := filepath.VolumeName(cleaned)
	volume := strings.TrimSuffix(volumeName, ":")

	withoutVolume := strings.TrimPrefix(cleaned, volumeName)
	withoutVolume = strings.TrimLeft(withoutVolume, "\\/")

	rawSegments := strings.FieldsFunc(withoutVolume, func(r rune) bool {
		return r == '\\' || r == '/'
	})
	if len(rawSegments) > 0 {
		rawSegments = rawSegments[:len(rawSegments)-1]
	}

	parts := make([]string, 0, len(rawSegments)+1)
	if normalized := sanitizeAliasPart(volume); normalized != "" {
		parts = append(parts, normalized)
	}

	for _, segment := range rawSegments {
		if normalized := sanitizeAliasPart(segment); normalized != "" {
			parts = append(parts, normalized)
		}
	}

	if len(parts) == 0 {
		return []string{"source"}
	}

	return parts
}

func aliasFromParts(parts []string) string {
	alias := strings.Join(parts, "_")
	if alias == "" {
		return "source"
	}
	return alias
}

func sanitizeAliasPart(part string) string {
	trimmed := strings.TrimSpace(part)
	if trimmed == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(trimmed))

	for _, r := range trimmed {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			for _, by := range []byte(string(r)) {
				b.WriteString(fmt.Sprintf("~%02X~", by))
			}
		}
	}

	if b.Len() == 0 {
		return "source"
	}

	return b.String()
}
