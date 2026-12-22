package backup

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"unicode/utf8"

	"github.com/phsc84/restoresafe/internal/config"
	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/format/container"
	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/logging"
	"github.com/phsc84/restoresafe/internal/problem"
	"github.com/phsc84/restoresafe/internal/security/cryptox"
	"github.com/phsc84/restoresafe/internal/security/recovery"
	"github.com/phsc84/restoresafe/internal/security/yubikey"
	"github.com/phsc84/restoresafe/internal/workflow/interact"
	"github.com/phsc84/restoresafe/internal/workflow/plan"
	"github.com/phsc84/restoresafe/internal/workflow/unlock"
)

// Injectable for tests.
var (
	checkYubiKeyConnectedFn = yubikey.CheckConnected
	countYubiKeysFn         = yubikey.CountConnected
	combineWithPasswordFn   = yubikey.CombineWithPassword
	generateRecoveryCodeFn  = recovery.Generate
	displayRecoveryCodeFn   = recovery.Code.Display
	unlockKeySetFn          = unlock.KeySet
)

// maxEnrollAttempts bounds retries of each enrollment step (password entry,
// recovery code confirmation).
const maxEnrollAttempts = 3

// obtainKeys unlocks the planned key set or runs enrollment. The caller must
// zero the returned master key.
func obtainKeys(u interact.UI, cfg *config.Config, backupDir string, keys plan.Keys, log *logging.Logger) (*container.KeySet, []byte, error) {
	if keys.Existing != nil {
		master, err := unlockKeySetFn(u, keys.Existing, unlock.Options{Action: "backup"}, log)
		if err != nil {
			return nil, nil, err
		}
		if err := proveKeySet(backupDir, keys.Source, keys.Existing, master); err != nil {
			cryptox.ZeroBytes(master)
			return nil, nil, err
		}
		log.Info("Existing keys unlocked (%s).", keys.Existing.Summary())
		return keys.Existing, master, nil
	}
	return enrollKeySet(u, cfg, log)
}

// proveKeySet authenticates the set the key set was read from with the
// unlocked master key, before the key set is copied into a new set (core spec
// 4.4.1, 6.3). The header is plaintext: someone who can write to the backup
// directory could change a slot that the unlocked one doesn't prove, such as
// the recovery slot, and every later backup would copy it. The set is read
// again for this, so existing, the key set the plan read before the user
// unlocked it, must be the one that is proven.
func proveKeySet(backupDir string, source naming.BackupEntry, existing *container.KeySet, master []byte) error {
	set, err := catalog.OpenSet(backupDir, source)
	if err != nil {
		return problem.Errorf("The keys of the backup %s can't be checked: %w.", source, err).WithRemedy(keySetRemedy)
	}
	defer set.Close()
	if !reflect.DeepEqual(set.Header.KeySet, *existing) {
		return problem.Errorf("The keys of the backup %s changed while the backup was being prepared. No backup was written.", source).WithRemedy("Start the backup again. If this happens again, check who else can write to the backup directory.")
	}
	keys, err := set.SectionKeys(master)
	if err != nil {
		return err
	}
	defer keys.Zero()
	if err := set.ProveKeySet(keys); err != nil {
		if errors.Is(err, cryptox.ErrCorrupted) {
			return problem.Errorf("The keys of the backup %s can't be used: its header was changed or doesn't belong to these keys. No backup was written.", source).WithRemedy(keySetRemedy)
		}
		return problem.Errorf("The keys of the backup %s can't be checked: %w.", source, err).WithRemedy(keySetRemedy)
	}
	return nil
}

const keySetRemedy = "Remove that backup from the backup directory, or choose New keys + full backup."

// yubiKeyRefusedReason is why the plan after a YubiKey refusal creates new
// keys.
const yubiKeyRefusedReason = "Your YubiKey didn't unlock the current keys"

// askAfterYubiKeyRefusal asks what to do when unlocking the existing keys
// failed with err. Only a YubiKey that didn't unlock them is asked about: a
// YubiKey that was reset or is another one can never unlock them again, and
// new keys are the way on. Any other failure, or a cancelled question,
// answers RefusalCancel, and the backup ends with err. refusals counts the
// refusals in a row, this one included.
func askAfterYubiKeyRefusal(u interact.UI, keys plan.Keys, err error, refusals int, log *logging.Logger) interact.YubiKeyRefusalAnswer {
	var yk *unlock.YubiKeyError
	if keys.Existing == nil || !errors.As(err, &yk) {
		return interact.RefusalCancel
	}
	log.Warn("%v", err)
	answer, qerr := u.YubiKeyRefused(interact.YubiKeyRefusal{RecoveryCode: keys.Existing.HasSlotType(container.SlotRecovery), Refusals: refusals})
	if qerr != nil {
		return interact.RefusalCancel
	}
	switch answer {
	case interact.RefusalRetry:
		log.Info("Trying the YubiKey again.")
	case interact.RefusalNewKeys:
		log.Info("New keys requested after the YubiKey didn't unlock the current keys.")
	}
	return answer
}

// newSlot is one slot to create during enrollment, with its secret.
type newSlot struct {
	slotType  string
	label     string
	secret    []byte
	challenge *yubikey.ChallengeData
	check     string
	// shown is the recovery code as the user saw it, which proves the
	// recovery slot (core spec 6.3 step 4).
	shown []byte
}

// enrollKeySet creates a new key set: a new password (unless YubiKey-only),
// YubiKey registration, and a recovery code (if configured, and always with a
// YubiKey). Every slot is checked to unlock before anything is written.
func enrollKeySet(u interact.UI, cfg *config.Config, log *logging.Logger) (*container.KeySet, []byte, error) {
	mode := cfg.AuthenticationMode
	// The plan blocked this already; a value outside the limits must never be
	// cut to the size of a parameter below.
	if _, err := newKeyIssues(cfg); err != nil {
		return nil, nil, err
	}
	memory := unlock.NewMemory(u)
	params := cryptox.Argon2Params{
		Time:     uint32(cfg.Argon2.Time),
		MemoryKB: uint32(cfg.Argon2.MemoryMB) * 1024,
		Threads:  uint8(cfg.Argon2.Threads),
	}

	var slots []newSlot
	defer func() {
		for _, s := range slots {
			cryptox.ZeroBytes(s.secret)
			cryptox.ZeroBytes(s.shown)
		}
	}()

	var password []byte
	if mode != config.AuthModeYubiKey {
		pw, err := readNewPassword(u, cfg.PasswordMinLength)
		if err != nil {
			return nil, nil, err
		}
		password = pw
		defer cryptox.ZeroBytes(password)
	}

	if mode == config.AuthModePassword {
		slots = append(slots, newSlot{slotType: container.SlotPassword, label: "Password", secret: append([]byte(nil), password...)})
	} else {
		slot, err := registerYubiKey(u, password, mode)
		if err != nil {
			return nil, nil, err
		}
		slots = append(slots, slot)
	}

	if cfg.CreatesRecoveryCode() {
		code, shown, err := createRecoveryCode(u)
		if err != nil {
			return nil, nil, err
		}
		slots = append(slots, newSlot{slotType: container.SlotRecovery, label: "Recovery code", secret: code.Secret(), check: code.Check(), shown: shown})
		code.Zero()
	}

	ks, master, err := container.NewKeySet(mode)
	if err != nil {
		return nil, nil, err
	}
	for _, s := range slots {
		if err := memory.Ensure(params.MemoryKB); err != nil {
			cryptox.ZeroBytes(master)
			return nil, nil, err
		}
		if err := ks.AddSlot(master, s.slotType, s.label, s.secret, params, s.challenge, s.check); err != nil {
			cryptox.ZeroBytes(master)
			return nil, nil, err
		}
	}

	// Prove every slot opens before any backup is written with these keys.
	for i, s := range slots {
		if err := memory.Ensure(params.MemoryKB); err != nil {
			cryptox.ZeroBytes(master)
			return nil, nil, err
		}
		secret, err := secretToProve(s)
		if err != nil {
			cryptox.ZeroBytes(master)
			return nil, nil, err
		}
		check, err := ks.Unlock(i, secret)
		cryptox.ZeroBytes(secret)
		if err != nil || !bytes.Equal(check, master) {
			cryptox.ZeroBytes(master)
			if s.shown != nil {
				return nil, nil, errShownCodeDoesntUnlock
			}
			return nil, nil, fmt.Errorf("Internal error: the new key slot %d doesn't unlock. No backup was written.", i)
		}
		cryptox.ZeroBytes(check)
	}
	if err := ks.Validate(); err != nil {
		cryptox.ZeroBytes(master)
		return nil, nil, problem.Errorf("Internal error: the new keys are invalid: %w.", err)
	}

	log.Info("New keys created (%s).", ks.Summary())
	return ks, master, nil
}

// enrollAttempt describes try n of a question while keys are created,
// after failure.
func enrollAttempt(n int, failure error) interact.Attempt {
	return interact.Attempt{N: n, Left: maxEnrollAttempts - n + 1, Failure: failure}
}

// readNewPassword asks for a new password (entered twice) of at least
// minLength characters, allowing corrections.
func readNewPassword(u interact.UI, minLength int) ([]byte, error) {
	if minLength < config.PasswordMinLengthFloor {
		minLength = config.DefaultPasswordMinLength
	}
	var failure error
	for attempt := 1; attempt <= maxEnrollAttempts; attempt++ {
		pw, err := u.NewPassword(interact.NewPasswordQuestion{MinLength: minLength, Attempt: enrollAttempt(attempt, failure)})
		if err != nil {
			if errors.Is(err, interact.ErrPasswordMismatch) || errors.Is(err, interact.ErrPasswordEmpty) {
				failure = err
				continue
			}
			return nil, err
		}
		if n := utf8.RuneCount(pw); n < minLength {
			cryptox.ZeroBytes(pw)
			failure = fmt.Errorf("The password has %d characters; at least %d are required.", n, minLength)
			continue
		}
		return pw, nil
	}
	return nil, problem.New("No valid new password was entered. No backup was written.")
}

// registerYubiKey registers the connected YubiKey: Windows asks for its PIN
// twice, to register the credential and to derive the secret.
func registerYubiKey(u interact.UI, password []byte, mode config.AuthMode) (newSlot, error) {
	if err := checkYubiKeyConnectedFn(); err != nil {
		return newSlot{}, yubikey.ErrRequired
	}
	combined, challengeJSON, err := combineWithPasswordFn(password, mode == config.AuthModeYubiKey)
	if err != nil {
		return newSlot{}, err
	}
	cd, err := yubikey.ParseChallengeJSON(challengeJSON)
	if err != nil {
		cryptox.ZeroBytes(combined)
		return newSlot{}, problem.Errorf("The YubiKey can't be registered: %w.", err)
	}
	return newSlot{slotType: container.RegularSlotType(mode), label: "YubiKey", secret: combined, challenge: &cd}, nil
}

// errShownCodeDoesntUnlock stops an enrollment whose recovery code, read as
// the user saw it, doesn't unlock the new keys.
var errShownCodeDoesntUnlock = problem.New("Internal error: the recovery code as it was shown doesn't unlock the new keys. No backup was written.").WithRemedy("Throw that recovery code away and start the backup again; it creates a new one.")

// secretToProve returns a copy of the secret that proves slot s: for the
// recovery slot, the code read from the text the user saw with the input
// rules of core spec 4.4.2; for any other slot, the secret it was created
// with. The caller zeroes it.
func secretToProve(s newSlot) ([]byte, error) {
	if s.shown == nil {
		return bytes.Clone(s.secret), nil
	}
	code, err := recovery.Parse(s.shown)
	if err != nil {
		return nil, errShownCodeDoesntUnlock
	}
	defer code.Zero()
	if code.Check() != s.check {
		return nil, errShownCodeDoesntUnlock
	}
	return code.Secret(), nil
}

// createRecoveryCode creates a new recovery code and shows it once. It
// returns the code and the text that was shown, which the caller zeroes.
func createRecoveryCode(u interact.UI) (recovery.Code, []byte, error) {
	code, err := generateRecoveryCodeFn()
	if err != nil {
		return recovery.Code{}, nil, err
	}
	display := displayRecoveryCodeFn(code)
	if err := u.ShowRecoveryCode(display); err != nil {
		cryptox.ZeroBytes(display)
		code.Zero()
		return recovery.Code{}, nil, err
	}
	return code, display, nil
}
