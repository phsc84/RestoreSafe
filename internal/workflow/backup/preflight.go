package backup

import (
	"fmt"
	"strings"
	"time"

	"github.com/phsc84/restoresafe/internal/config"
	"github.com/phsc84/restoresafe/internal/format/archive"
	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/fsx"
	"github.com/phsc84/restoresafe/internal/problem"
	"github.com/phsc84/restoresafe/internal/security/cryptox"
	"github.com/phsc84/restoresafe/internal/security/yubikey"
	"github.com/phsc84/restoresafe/internal/workflow/interact"
	"github.com/phsc84/restoresafe/internal/workflow/job"
	"github.com/phsc84/restoresafe/internal/workflow/plan"
	"github.com/phsc84/restoresafe/internal/workflow/unlock"
)

// proposal is one plan of the backup as the user sees it: the sources, the
// keys and folder plans chosen for them, and the space they need. The
// details report and the plan are both built from it, so they describe the
// same backup.
type proposal struct {
	cfg       *config.Config
	backupDir string
	sources   []plan.Source
	keys      plan.Keys
	folders   map[string]*plan.Folder
	est       spaceEstimate
}

// report describes what the backup will do: each source directory with its
// backup type, the backup directory, the keys, and the settings. The issues
// that block the backup are added by backupPreflightIssues.
func (p proposal) report(checkYubiKeyConnected func() error) interact.Report {
	var maxPartCount int64
	splitSizeBytes := p.cfg.SplitSizeMB * 1024 * 1024
	for _, size := range p.est.sizes {
		if parts := estimatePartCountWithMargin(size, splitSizeBytes); parts > maxPartCount {
			maxPartCount = parts
		}
	}
	freeBytes, freeErr := fsx.QueryFreeSpaceBytes(p.backupDir)

	directories := []interact.Row{interact.Heading("Source directory(s)")}
	for _, src := range p.sources {
		baseName := naming.DirectoryBaseName(src.Resolved)
		backupName := src.BackupName
		if backupName == "" {
			backupName = baseName
		}
		var details []string
		if backupName != baseName {
			details = append(details, "backup name: "+backupName)
		}

		if src.Err != nil {
			directories = append(directories, interact.Item(interact.StatusError, src.Resolved, append(details, src.Err.Error())...))
			continue
		}
		status := interact.StatusOK
		if src.Warning != "" {
			status = interact.StatusWarn
			details = append(details, src.Warning)
		}
		if folder := p.folders[backupName]; folder != nil && !src.Skip {
			reasonLabel := "reason: "
			if folder.IsDiff() {
				reasonLabel = ""
			}
			details = append(details, fmt.Sprintf("%s backup (%s%s)", folder.Label(), reasonLabel, folder.Reason))
		}
		directories = append(directories, interact.Item(status, src.Resolved, details...))
	}
	for _, warning := range p.est.warnings {
		directories = append(directories, interact.Item(interact.StatusWarn, "size estimate: "+warning))
	}
	directories = append(directories, interact.Heading("Backup directory"), interact.Item(interact.StatusOK, p.backupDir))
	directories = append(directories, job.AuthRows(p.cfg.AuthenticationMode.Label(), p.cfg.UseYubiKey(), "backup", checkYubiKeyConnected)...)
	directories = append(directories, keyPlanRows(p.keys)...)

	settings := []interact.Row{interact.Field("Needed space", p.est.neededText())}
	if p.est.anyDiff {
		settings = append(settings, interact.Item(interact.StatusInfo, "The estimate leaves out files moved or renamed since the full backup; a differential stores them again."))
	}
	if freeErr != nil {
		settings = append(settings, interact.Field("Free space", problem.Format("unknown (%v)", freeErr)))
	} else {
		settings = append(settings, interact.Field("Free space", fsx.FormatBytesBinary(freeBytes)))
	}
	settings = append(settings, interact.Field("Split size", fmt.Sprintf("%d MB", p.cfg.SplitSizeMB)))
	if len(p.est.sizes) > 0 && splitSizeBytes > 0 {
		if advisory := partCountAdvisory(maxPartCount); advisory != "" {
			settings = append(settings, interact.Item(interact.StatusWarn, advisory))
		}
	}
	settings = append(settings, interact.Field("Retention", retentionSummary(p.cfg.RetentionKeep, p.cfg.Differential.RetentionKeepDifferentials)))
	verifyAfter := "disabled"
	if p.cfg.VerifyAfterBackup {
		verifyAfter = "enabled"
	}
	settings = append(settings, interact.Field("Verify after backup", verifyAfter))
	excludeInfo := "none"
	if n := len(p.cfg.Exclude); n > 0 {
		excludeInfo = strings.Join(p.cfg.Exclude, ", ")
	}
	settings = append(settings, interact.Field("Exclude", excludeInfo))
	unreadable := "abort backup (fail)"
	if p.cfg.SkipUnreadableFiles() {
		unreadable = "skip and warn (skip)"
	}
	settings = append(settings,
		interact.Field("Unreadable files", unreadable),
	)
	settings = append(settings, argon2Rows(p.cfg, p.keys)...)
	settings = append(settings, interact.Field("Log level", strings.ToLower(p.cfg.LogLevel)))

	return interact.Report{Title: "Backup preflight", Sections: []interact.Section{{Rows: directories}, {Rows: settings}}}
}

// keyPlanRows state whether the run reuses the existing keys or creates new
// ones, and what that means for the user.
func keyPlanRows(keys plan.Keys) []interact.Row {
	if keys.Existing != nil {
		return []interact.Row{interact.Field("Keys", "existing keys, "+keys.Existing.Summary())}
	}
	return []interact.Row{
		interact.Field("Keys", "new keys will be created"),
		interact.Item(interact.StatusInfo, keys.NewKeysReason+": new keys will be created and every source directory gets a full backup."),
		interact.Item(interact.StatusInfo, "Passwords, YubiKey registrations, and recovery codes of earlier keys do not open the new backups (they still open older backups)."),
	}
}

// argon2Rows state the Argon2id settings that protect this backup: those
// stored in reused keys, or the configured ones of new keys.
func argon2Rows(cfg *config.Config, keys plan.Keys) []interact.Row {
	set := cfg.Argon2
	if keys.Existing != nil {
		set = keys.Existing.Settings()
	}
	rows := []interact.Row{interact.Field("KDF (Argon2id)", fmt.Sprintf("time=%d  memory=%d MB  threads=%d", set.Time, set.MemoryMB, set.Threads))}
	if keptSettings(cfg, keys) != nil {
		rows = append(rows, interact.Item(interact.StatusInfo, "These are the settings stored in your keys; argon2 in config.yaml has others, which count only for new keys."))
	}
	return rows
}

// keptSettings returns the settings stored in reused keys when the
// configuration has others; nil otherwise.
func keptSettings(cfg *config.Config, keys plan.Keys) *config.Argon2 {
	if keys.Existing == nil {
		return nil
	}
	if set := keys.Existing.Settings(); set != cfg.Argon2 {
		return &set
	}
	return nil
}

// backupPreflightIssues runs the checks that block a backup and returns them
// as report issues, together with the error of the first failed check.
// partErr is the result of validateBackupPartCount, which does not depend on
// the plan. A differential whose estimate fits, but that would not fit if it
// stored every file again, gets a warning instead of an error.
func backupPreflightIssues(backupDir string, sources []plan.Source, est spaceEstimate, partErr, yubiKeysErr error) ([]interact.Issue, error) {
	var issues []interact.Issue
	var first error
	targetWarn, targetErr := validateTargetSpaceForBackup(backupDir, est)
	for _, check := range []struct {
		err  error
		code interact.Code
	}{
		{validateSourceDirectories(sources), sourceProblemCode(sources)},
		{targetErr, interact.CodeSpaceInsufficient},
		{partErr, interact.CodePartLimit},
		{yubiKeysErr, interact.CodeYubiKeysConnected},
	} {
		if check.err == nil {
			continue
		}
		if first == nil {
			first = check.err
		}
		issue := interact.IssueOf(interact.StatusError, check.code, check.err)
		issues = append(issues, issue)
	}
	if targetWarn != "" {
		issues = append(issues, interact.Issue{Status: interact.StatusWarn, Code: interact.CodeSpaceEstimateOnly, Text: targetWarn})
	}
	return issues, first
}

// newKeyIssues checks the argon2 settings for a backup that creates keys
// (KDF spec 5.1): the issues, and the first that blocks it as an error. A
// setting outside the read limits blocks, one outside the enrollment limits
// is a warning, and so is more memory than the default, which every PC that
// restores needs.
func newKeyIssues(cfg *config.Config) ([]interact.Issue, error) {
	const remedy = "Change it in config.yaml, or remove the argon2 settings to use the defaults."
	var issues []interact.Issue
	var first error
	add := func(status interact.Status, code interact.Code, err error) {
		issues = append(issues, interact.IssueOf(status, code, err))
		if status == interact.StatusError && first == nil {
			first = err
		}
	}
	for _, f := range cfg.Argon2.Findings() {
		status, code := interact.StatusWarn, interact.CodeArgon2NotAdvised
		if f.OutOfRange {
			status, code = interact.StatusError, interact.CodeArgon2OutOfRange
		}
		add(status, code, problem.New(f.Text()).WithRemedy(remedy))
	}
	if first != nil {
		return issues, first
	}
	if err := enrollErrorFn(cfg.Argon2.MemoryMB); err != nil {
		add(interact.StatusError, interact.CodeMemoryInsufficient, err)
	} else if need := uint64(cfg.Argon2.MemoryMB) << 20; need > uint64(cryptox.DefaultArgon2Params.MemoryKB)<<10 {
		add(interact.StatusWarn, interact.CodeNewKeysMemory, problem.Errorf("New keys need %s of memory on every PC that restores these backups.", fsx.FormatMemory(need)))
	}
	return issues, first
}

// enrollErrorFn is replaced in tests.
var enrollErrorFn = unlock.EnrollError

// sourceProblemCode is CodeSourceMissing when a source directory does not
// exist, CodeSourceInvalid for any other problem with the sources.
func sourceProblemCode(sources []plan.Source) interact.Code {
	for _, src := range sources {
		if src.Err != nil && job.SourceProblemCode(src.Err) == interact.CodeSourceMissing {
			return interact.CodeSourceMissing
		}
	}
	return interact.CodeSourceInvalid
}

func validateSourceDirectories(sources []plan.Source) error {
	return job.ValidatePreflightItems(
		sources,
		func(src plan.Source) bool { return src.Err != nil },
		"One folder can't be backed up.", "%d folders can't be backed up.",
		"Solve the problems listed, then start the backup again.",
	)
}

// spaceWarning is the warning for a differential that fits by its estimate
// but not if it stored every file again.
func spaceWarning(where string, est spaceEstimate, freeBytes uint64) string {
	return fmt.Sprintf("Enough free space %s for the files changed since the full backup (about %s), but not if the differential stores everything again (up to %s; free: %s). Moved or renamed files count as new. If the space runs out, the backup stops and removes the unfinished backup set.",
		where, fsx.FormatBytesBinary(uint64(est.likely)), fsx.FormatBytesBinary(uint64(est.full)), fsx.FormatBytesBinary(freeBytes))
}

// validateTargetSpaceForBackup checks the free space in the backup
// directory: an error when even the estimate does not fit, a warning when
// only the estimate fits.
func validateTargetSpaceForBackup(backupDir string, est spaceEstimate) (warning string, err error) {
	freeBytes, err := fsx.QueryFreeSpaceBytes(backupDir)
	if err != nil {
		return "", nil
	}
	if fsx.IsSpaceInsufficient(est.likely, freeBytes) {
		return "", fsx.InsufficientBackupSpace(uint64(est.likely), freeBytes)
	}
	if est.anyDiff && fsx.IsSpaceInsufficient(est.full, freeBytes) {
		return spaceWarning("in the backup directory", est, freeBytes), nil
	}
	return "", nil
}

const (
	// partCountSafetyMarginPercent inflates the raw source size before
	// estimating the part count. The encrypted stream carries the source data
	// plus TAR framing (a 512-byte header and padding per file) and a small
	// per-chunk encryption tag, so the on-disk size is always somewhat larger
	// than the raw directory size. The margin keeps backups whose estimate sits
	// just under the limit from silently crossing it at runtime.
	partCountSafetyMarginPercent = 5

	// partCountWarnThreshold is the estimated part count (with margin) at which
	// the preflight warns that a source is approaching the limit, so users can
	// raise split_size_mb before a growing backup eventually crosses it.
	partCountWarnThreshold = naming.MaxPartSequence * 9 / 10
)

// estimatePartCount returns the number of fixed-size parts needed to hold
// sizeBytes (ceiling division). splitSizeBytes <= 0 yields 0.
func estimatePartCount(sizeBytes, splitSizeBytes int64) int64 {
	if splitSizeBytes <= 0 {
		return 0
	}
	return (sizeBytes + splitSizeBytes - 1) / splitSizeBytes
}

// estimatePartCountWithMargin estimates the part count after inflating the raw
// size by partCountSafetyMarginPercent to account for archive and encryption
// overhead.
func estimatePartCountWithMargin(sizeBytes, splitSizeBytes int64) int64 {
	withMargin := sizeBytes + sizeBytes*partCountSafetyMarginPercent/100
	return estimatePartCount(withMargin, splitSizeBytes)
}

// partCountAdvisory returns a preflight warning when the largest source is near
// (but not over) the part limit. Over-limit backups are hard-stopped by
// validateBackupPartCount with a clear error, so they return no advisory here.
func partCountAdvisory(maxPartCount int64) string {
	if maxPartCount > naming.MaxPartSequence || maxPartCount < partCountWarnThreshold {
		return ""
	}
	return fmt.Sprintf(
		"The largest folder needs about %d of the %d files one backup can have. Set a larger split_size_mb in config.yaml before it grows further.",
		maxPartCount, naming.MaxPartSequence,
	)
}

// validateBackupPartCount rejects backups that would produce more part files
// than the naming scheme can represent (see naming.MaxPartSequence). Each source
// directory is written as its own sequence of parts starting at 1, so the limit
// is checked per source. The estimate uses the source size and configured split
// size (plus a safety margin for overhead); both are known before the backup starts.
func validateBackupPartCount(cfg *config.Config, sources []plan.Source) error {
	splitSizeBytes := cfg.SplitSizeMB * 1024 * 1024
	if splitSizeBytes <= 0 {
		return nil
	}

	for _, source := range sources {
		if source.Err != nil || source.Skip {
			continue
		}

		size, err := fsx.DirectorySizeBytes(source.Resolved)
		if err != nil {
			// Size could not be determined; the runtime path handles I/O errors.
			continue
		}

		estimatedParts := estimatePartCountWithMargin(size, splitSizeBytes)
		if estimatedParts > naming.MaxPartSequence {
			return problem.Errorf("The backup of %s (%s) would need about %d files of %d MB; one backup can have %d.", problem.Path(source.Resolved), fsx.FormatBytesBinary(uint64(size)), estimatedParts, cfg.SplitSizeMB, naming.MaxPartSequence).WithRemedy("Set a larger split_size_mb in config.yaml, or back up its subfolders one by one.")
		}
	}

	return nil
}

func runnableSourceCount(sources []plan.Source) int {
	count := 0
	for _, source := range sources {
		if source.Err != nil || source.Skip {
			continue
		}
		count++
	}
	return count
}

// spaceEstimate is the space a backup run needs, estimated from the sources
// before the password is asked (the list of files in a full backup is
// encrypted, so the exact changes of a differential are not known yet).
type spaceEstimate struct {
	// full is the size of all files: what the run stores if every
	// differential stored every file again.
	full int64
	// likely counts all files of full backups and, for differentials, the
	// files written or created since their full backup (see
	// archive.MeasureSource).
	likely int64
	// anyDiff is set when a directory gets a differential.
	anyDiff bool
	// sizes are the sizes of all files per measured source, for the part
	// count.
	sizes []int64
	// folders are full and likely per backup name.
	folders map[string]folderSize
	// warnings name sources that could not be measured.
	warnings []string
}

// folderSize is the measured size of one source directory, with what its
// backup leaves out and what it downloads (archive.SourceMeasure).
type folderSize struct {
	full, likely              int64
	leftOut, badNames, online int
	onlineBytes               int64
}

// sourceSizes are the sizes of the source directories, measured once and
// reused for every plan the user looks at.
type sourceSizes struct {
	// names are the measured backup names, in source order.
	names []string
	// measures hold the size of all files and of those changed since the
	// base of the differential planned when they were measured.
	measures map[string]archive.SourceMeasure
	// diffs are the backup names whose Changed is relative to a base.
	diffs    map[string]bool
	warnings []string
}

// measureSourceFn measures a source; a variable so that tests can count the
// walks of a backup (refactoring 2.2 RF-143).
var measureSourceFn = archive.MeasureSource

// measureSources measures every source that will be backed up, once,
// following the exclude patterns. For a directory that gets a differential
// in plans, it also counts the files changed since the full backup.
func measureSources(cfg *config.Config, backupDir string, sources []plan.Source, plans map[string]*plan.Folder) sourceSizes {
	sizes := sourceSizes{measures: make(map[string]archive.SourceMeasure), diffs: make(map[string]bool)}
	for _, src := range sources {
		if src.Err != nil || src.Skip {
			continue
		}
		name := src.BackupName
		if name == "" {
			name = naming.DirectoryBaseName(src.Resolved)
		}
		var since time.Time
		if folder := plans[name]; folder.IsDiff() {
			since = folder.Base.Created()
			sizes.diffs[name] = true
		}
		m, err := measureSourceFn(archive.BuildOptions{SourceDir: src.Resolved, ExcludeDirs: []string{backupDir}, Exclude: cfg.ExcludeMatcher}, since)
		if err != nil {
			sizes.warnings = append(sizes.warnings, problem.Format("%s (%v)", src.Resolved, err))
			continue
		}
		sizes.names = append(sizes.names, name)
		sizes.measures[name] = m
	}
	return sizes
}

// totals returns the size of each measured source by backup name: the total
// of its progress bar, so that the backup needn't walk it once more.
func (s sourceSizes) totals() map[string]int64 {
	out := make(map[string]int64, len(s.names))
	for _, name := range s.names {
		out[name] = s.measures[name].Total
	}
	return out
}

// estimate returns the space needed by plans: a differential is expected to
// store its changed files, a full backup all files.
func (s sourceSizes) estimate(plans map[string]*plan.Folder) spaceEstimate {
	est := spaceEstimate{folders: make(map[string]folderSize), warnings: s.warnings}
	for _, name := range s.names {
		m := s.measures[name]
		size := folderSize{full: m.Total, likely: m.Total, leftOut: m.LeftOut, badNames: m.BadNames, online: m.Online, onlineBytes: m.OnlineBytes}
		if plans[name].IsDiff() && s.diffs[name] {
			size.likely = m.Changed
			est.anyDiff = true
		}
		est.full += size.full
		est.likely += size.likely
		est.sizes = append(est.sizes, m.Total)
		est.folders[name] = size
	}
	return est
}

// neededText describes the needed space for the preflight.
func (est spaceEstimate) neededText() string {
	if !est.anyDiff {
		return fsx.FormatBytesBinary(uint64(est.full))
	}
	return fmt.Sprintf("about %s (files changed since the full backup); up to %s if everything is stored again",
		fsx.FormatBytesBinary(uint64(est.likely)), fsx.FormatBytesBinary(uint64(est.full)))
}

// plan describes the plan for the user: what happens to each source
// directory, the space, the keys, and what retention removes afterwards. It
// uses the values the details report was built from.
func (p proposal) plan(removes []catalog.SetInfo, fullRequested bool, details interact.Report) interact.BackupPlan {
	bp := interact.BackupPlan{
		BackupDir:     p.backupDir,
		NeededBytes:   p.est.likely,
		AllBytes:      p.est.full,
		FreeBytes:     -1,
		Keys:          keyPlanFor(p.cfg, p.keys),
		VerifyAfter:   p.cfg.VerifyAfterBackup,
		Removes:       removes,
		FullRequested: fullRequested,
		Issues:        details.Issues,
		Details:       details,
	}
	if free, err := fsx.QueryFreeSpaceBytes(p.backupDir); err == nil {
		bp.FreeBytes = int64(free)
	}
	for _, src := range p.sources {
		fp := interact.FolderPlan{Name: src.BackupName, Path: src.Resolved, Skipped: src.Skip, Warning: src.Warning, Note: src.Note}
		if src.Err != nil {
			fp.Problem, fp.Remedy = problem.Split(src.Err)
		} else if folder := p.folders[src.BackupName]; folder != nil && !src.Skip {
			fp.Reason = folder.Reason
			if folder.IsDiff() {
				fp.Differential = true
				fp.DiffNumber = folder.DiffNumber
				fp.Base = folder.Base.Entry
				fp.BaseCreated = folder.Base.Created()
			}
			size := p.est.folders[src.BackupName]
			fp.EstimatedBytes, fp.AllBytes = size.likely, size.full
			fp.LeftOut, fp.BadNames, fp.Online, fp.OnlineBytes = size.leftOut, size.badNames, size.online, size.onlineBytes
		}
		bp.Folders = append(bp.Folders, fp)
	}
	return bp
}

// keyPlanFor says which keys lock the new backups and which prompts unlock
// or create them.
func keyPlanFor(cfg *config.Config, keys plan.Keys) interact.KeyPlan {
	if ks := keys.Existing; ks != nil {
		mode := ks.AuthMode
		kp := interact.KeyPlan{Created: ks.Created(), Summary: ks.Summary(), Password: mode != config.AuthModeYubiKey, YubiKey: mode.UsesYubiKey(), Kept: keptSettings(cfg, keys)}
		// New keys would be stronger only with settings that are.
		if len(cfg.Argon2.Findings()) == 0 {
			kp.WeakMemory = uint64(ks.WeakMemory()) << 10
		}
		return kp
	}
	return interact.KeyPlan{New: true, NewKeysReason: keys.NewKeysReason, Password: !cfg.IsYubiKeyOnly(), YubiKey: cfg.UseYubiKey(), RecoveryCode: cfg.CreatesRecoveryCode()}
}

// severalYubiKeys returns an error when the keys the backup uses need a
// YubiKey and more than one is connected: new keys would register the one
// the user touches, and nothing would say which (GUI spec decision 12).
func severalYubiKeys(cfg *config.Config, keys plan.Keys) error {
	mode := cfg.AuthenticationMode
	if keys.Existing != nil {
		mode = keys.Existing.AuthMode
	}
	if !mode.UsesYubiKey() {
		return nil
	}
	if n, err := countYubiKeysFn(); err == nil && n > 1 {
		return yubikey.SeveralError(n)
	}
	return nil
}
