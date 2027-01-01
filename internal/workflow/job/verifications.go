package job

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"

	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/format/container"
	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/logging"
	"github.com/phsc84/restoresafe/internal/problem"
	"github.com/phsc84/restoresafe/internal/security/cryptox"
)

// Verifications are the newest verification results of the sets in a backup
// directory, from the facts of its logs (GUI spec 11.4). The facts aren't
// authenticated, so a good result leads to nothing but a display, and a
// failed one only to the careful choice: a full backup, and more backups kept
// (core spec 6.1, 9).
type Verifications struct {
	// Newest is the newest result by the name of its set.
	Newest map[string]logging.Fact
	// runs are the runs whose logs hold them.
	runs map[string]naming.BackupID
	// nonces maps the names of the sets to their FactNonce.
	nonces map[string]string
}

// NewVerifications returns the results about the sets infos, none yet.
func NewVerifications(infos []catalog.SetInfo) *Verifications {
	v := &Verifications{Newest: make(map[string]logging.Fact), runs: make(map[string]naming.BackupID), nonces: make(map[string]string)}
	for _, info := range infos {
		if info.Header != nil {
			v.nonces[info.Entry.String()] = info.Header.FactNonce()
		}
	}
	return v
}

// ReadVerifications reads the results from every log in backupDir. A log
// that can't be read has none.
func ReadVerifications(backupDir string, infos []catalog.SetInfo) *Verifications {
	v := NewVerifications(infos)
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		return v
	}
	for _, e := range entries {
		_, run, ok := naming.ParseLogFileName(e.Name())
		if !ok || e.IsDir() {
			continue
		}
		if facts, err := logging.ReadFacts(filepath.Join(backupDir, e.Name())); err == nil {
			v.Add(run, facts)
		}
	}
	return v
}

// Add adds the results in facts, from the log of run, without those of sets
// that couldn't be read.
func (v *Verifications) Add(run naming.BackupID, facts logging.RunFacts) {
	for set, fact := range facts.Verify {
		if fact.Unreadable || !v.Belongs(fact) {
			continue
		}
		if known, ok := v.Newest[set]; !ok || fact.Time.After(known.Time) {
			v.Newest[set], v.runs[set] = fact, run
		}
	}
}

// Belongs reports whether fact is about the set of its name that is in the
// backup directory now (GUI spec 11.4): a fact with a nonce only if the set
// has that nonce, so a differential deleted by hand doesn't lend its result
// to the next one, which gets its number; a fact without one (logs of 2.2
// and earlier) by its name.
func (v *Verifications) Belongs(fact logging.Fact) bool {
	if fact.Nonce == "" {
		return true
	}
	nonce, ok := v.nonces[fact.Set]
	return !ok || nonce == fact.Nonce
}

// Mark sets VerifyFailed of every set in infos whose newest result is a
// failure, and returns the runs whose logs say so.
func (v *Verifications) Mark(infos []catalog.SetInfo) []naming.BackupID {
	var runs []naming.BackupID
	for i := range infos {
		name := infos[i].Entry.String()
		infos[i].VerifyFailed = v.Newest[name].Result == logging.ResultFailed
		if infos[i].VerifyFailed {
			runs = append(runs, v.runs[name])
		}
	}
	return runs
}

// RecordDamage writes the result of a failed verification for the set entry,
// whose header is h, when err says that its data is damaged: the operation
// that came across it found what a verification finds. Any other err, such as
// a file in use, says nothing about the backup.
func RecordDamage(log *logging.Logger, entry naming.BackupEntry, h *container.Header, err error) {
	if errors.Is(err, cryptox.ErrCorrupted) || errors.Is(err, cryptox.ErrMalformed) {
		RecordVerifyFailed(log, entry, h, err)
	}
}

// RecordVerifyFailed writes the result of a verification of the set entry,
// whose header is h (nil when it can't be read), that failed with err.
func RecordVerifyFailed(log *logging.Logger, entry naming.BackupEntry, h *container.Header, err error) {
	fact := logging.Fact{Kind: logging.FactVerify, Result: logging.ResultFailed, Set: entry.String(), Error: err.Error(), Unreadable: outOfReach(err)}
	if h != nil {
		fact.Nonce = h.FactNonce()
	}
	log.Fact(fact)
}

// outOfReach reports whether err says that Windows couldn't read a set, as
// when a network drive is gone or another program has a file open. A drive
// that can't read its own data back is another matter: the set is damaged.
func outOfReach(err error) bool {
	switch windows.Errno(problem.SystemCode(err)) {
	case 0, windows.ERROR_CRC, windows.ERROR_SECTOR_NOT_FOUND, windows.ERROR_IO_DEVICE, windows.ERROR_FILE_CORRUPT, windows.ERROR_DISK_CORRUPT:
		return false
	}
	return true
}
