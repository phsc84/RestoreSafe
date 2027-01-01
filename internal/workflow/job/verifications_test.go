package job

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/format/container"
	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/logging"
	"github.com/phsc84/restoresafe/internal/problem"
	"github.com/phsc84/restoresafe/internal/security/cryptox"
	"github.com/phsc84/restoresafe/internal/testutil"
)

func verifiedSet(chain, nonce string) catalog.SetInfo {
	return catalog.SetInfo{
		Entry:  naming.BackupEntry{DirectoryName: "Docs", ChainID: naming.BackupID(chain), Date: "2026-09-01"},
		Header: &container.Header{SetNonce: []byte(strings.Repeat(nonce, 16))},
	}
}

// The newest result decides, whichever log it is in, and only one about the
// set that is there now.
func TestVerificationsMarkTheSetsWhoseNewestResultFailed(t *testing.T) {
	t.Parallel()
	infos := []catalog.SetInfo{verifiedSet("AAA001", "aa"), verifiedSet("BBB002", "bb"), verifiedSet("CCC003", "cc"), verifiedSet("DDD004", "dd")}
	infos[3].VerifyFailed = true // from before
	at := time.Date(2026, 9, 2, 12, 0, 0, 0, time.Local)
	fact := func(i int, result string, hours int) logging.Fact {
		return logging.Fact{Result: result, Set: infos[i].Entry.String(), Nonce: infos[i].Header.FactNonce(), Time: at.Add(time.Duration(hours) * time.Hour)}
	}
	other := fact(2, logging.ResultFailed, 9)
	other.Nonce = "0123456789abcdef"
	facts := func(list ...logging.Fact) logging.RunFacts {
		f := logging.RunFacts{Verify: make(map[string]logging.Fact)}
		for _, fact := range list {
			f.Verify[fact.Set] = fact
		}
		return f
	}
	v := NewVerifications(infos)
	v.Add("RUN001", facts(fact(0, logging.ResultOK, 1), fact(1, logging.ResultFailed, 1)))
	v.Add("RUN002", facts(fact(0, logging.ResultFailed, 2), fact(1, logging.ResultOK, 2), other))
	v.Add("RUN003", facts(fact(0, logging.ResultOK, 0)))
	runs := v.Mark(infos)
	if !infos[0].VerifyFailed || infos[1].VerifyFailed || infos[2].VerifyFailed || infos[3].VerifyFailed || !slices.Equal(runs, []naming.BackupID{"RUN002"}) {
		t.Errorf("marked %v, runs %v", infos, runs)
	}
}

// Every log of the directory counts, also one of a run without sets; what
// only looks like a log doesn't.
func TestReadVerificationsReadsEveryLog(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	infos := []catalog.SetInfo{verifiedSet("AAA001", "aa"), verifiedSet("BBB002", "bb"), verifiedSet("CCC003", "cc")}
	write := func(path string, info catalog.SetInfo, nonce string) {
		t.Helper()
		log, err := logging.NewLogger(path, "info")
		if err != nil {
			t.Fatal(err)
		}
		log.Fact(logging.Fact{Kind: logging.FactVerify, Result: logging.ResultFailed, Set: info.Entry.String(), Nonce: nonce})
		log.Close()
	}
	write(naming.LogFileName(dir, "2026-09-01", "AAA001"), infos[0], infos[0].Header.FactNonce())
	write(naming.LogFileName(dir, "2026-09-02", "GONE22"), infos[1], "") // as up to 2.2
	write(filepath.Join(dir, "other.log"), infos[2], "")
	if err := os.Mkdir(naming.LogFileName(dir, "2026-09-03", "DIR333"), 0o750); err != nil {
		t.Fatal(err)
	}
	runs := ReadVerifications(dir, infos).Mark(infos)
	if !infos[0].VerifyFailed || !infos[1].VerifyFailed || infos[2].VerifyFailed || !slices.Equal(runs, []naming.BackupID{"AAA001", "GONE22"}) {
		t.Errorf("marked %v, runs %v", infos, runs)
	}
}

func TestReadVerificationsWithoutADirectory(t *testing.T) {
	t.Parallel()
	if v := ReadVerifications(filepath.Join(t.TempDir(), "gone"), nil); len(v.Newest) != 0 {
		t.Errorf("got %v", v.Newest)
	}
}

// Only damage is recorded as such: a file in use says nothing about the set.
func TestRecordDamage(t *testing.T) {
	t.Parallel()
	info := verifiedSet("AAA001", "aa")
	log, out := testutil.NewLog(t, "info")
	RecordDamage(log, info.Entry, info.Header, errors.New("in use"))
	if got := out(); strings.Contains(got, `"kind":"verify"`) {
		t.Errorf("recorded: %s", got)
	}

	for _, cause := range []error{cryptox.ErrCorrupted, cryptox.ErrMalformed} {
		log, out := testutil.NewLog(t, "info")
		RecordDamage(log, info.Entry, info.Header, problem.Errorf("The full backup can't be used: %w.", cause))
		if got := out(); !strings.Contains(got, `"kind":"verify","result":"failed","set":"`+info.Entry.String()+`","nonce":"`+info.Header.FactNonce()+`"`) {
			t.Errorf("got %s", got)
		}
	}
}

// A set that Windows couldn't read isn't damaged, and the page must not call
// it that; a drive that can't read its own data back is damaged.
func TestAFailureToReadIsNoDamage(t *testing.T) {
	t.Parallel()
	info := verifiedSet("AAA001", "aa")
	for name, tc := range map[string]struct {
		err     error
		damaged bool
	}{
		"network gone":  {&os.PathError{Op: "read", Path: "x", Err: windows.ERROR_NETNAME_DELETED}, false},
		"in use":        {problem.Errorf("The backup file can't be opened: %w.", windows.ERROR_SHARING_VIOLATION), false},
		"gone":          {&os.PathError{Op: "open", Path: "x", Err: windows.ERROR_PATH_NOT_FOUND}, false},
		"bad sector":    {&os.PathError{Op: "read", Path: "x", Err: windows.ERROR_CRC}, true},
		"checksum":      {cryptox.ErrCorrupted, true},
		"wrong content": {problem.New("The content doesn't match its checksum."), true},
	} {
		path := naming.LogFileName(t.TempDir(), "2026-09-01", "AAA001")
		log, err := logging.NewLogger(path, "info")
		if err != nil {
			t.Fatal(err)
		}
		RecordVerifyFailed(log, info.Entry, info.Header, tc.err)
		log.Close()
		infos := []catalog.SetInfo{info}
		v := ReadVerifications(filepath.Dir(path), infos)
		v.Mark(infos)
		if _, known := v.Newest[info.Entry.String()]; infos[0].VerifyFailed != tc.damaged || known != tc.damaged {
			t.Errorf("%s: marked as damaged %v, want %v", name, infos[0].VerifyFailed, tc.damaged)
		}
	}
}
