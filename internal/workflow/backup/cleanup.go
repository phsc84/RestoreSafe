package backup

import (
	"errors"

	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/logging"
	"github.com/phsc84/restoresafe/internal/security/cryptox"
	"github.com/phsc84/restoresafe/internal/workflow/plan"
)

// cleanUp applies retention after the run wrote the sets written, and returns
// the number of warnings. A full backup that can't be read doesn't count as
// one to keep (core spec 9, SF-105).
func (o *operation) cleanUp(sources []plan.Source, hold map[string]bool, written []naming.BackupEntry) (warnings int) {
	usable := func(full catalog.SetInfo) bool {
		if full.Header.KeySet.ID != o.keySet.ID {
			return true // the run doesn't have its keys, so it can't tell
		}
		_, err := loadBase(o.backupDir, &full, o.keySet, o.master)
		if err == nil {
			return true
		}
		o.log.Warn("The full backup %s can't be read (%v). It doesn't count as one of the backups to keep, so an older one stays.", full.Entry.String(), err)
		o.recordDamage(full, err)
		warnings++
		return false
	}
	known := &knownSets{before: o.before, usable: usable}
	if err := applyRetentionPolicy(o.backupDir, known, o.cfg.RetentionKeep, o.cfg.Differential.RetentionKeepDifferentials, sources, hold, o.log, written...); err != nil {
		o.log.Warn("  Old backups weren't cleaned up: %v", err)
		warnings++
	}
	return warnings
}

// recordDamage records that the run found info damaged, as a verification
// does, so the health check and Restore backup say so. Any other err, such as
// a file in use, says nothing about the backup.
func (o *operation) recordDamage(info catalog.SetInfo, err error) {
	if errors.Is(err, cryptox.ErrCorrupted) {
		o.log.Fact(logging.Fact{Kind: logging.FactVerify, Result: logging.ResultFailed, Set: info.Entry.String(), Nonce: info.Header.FactNonce(), Error: err.Error()})
	}
}
