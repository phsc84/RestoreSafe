package interact

import "github.com/phsc84/restoresafe/internal/format/naming"

// Phase is the part of an operation that is running.
type Phase int

const (
	// PhaseNone marks a report without a phase.
	PhaseNone Phase = iota
	// PhaseUnlocking unlocks or creates the keys (Argon2 takes seconds; a
	// Windows Security prompt may be open).
	PhaseUnlocking
	// PhaseBackingUp writes the backup of one source directory.
	PhaseBackingUp
	// PhaseVerifying checks one backup set (after a backup, or as the verify
	// operation).
	PhaseVerifying
	// PhaseCleaningUp removes old backups according to the retention rules.
	PhaseCleaningUp
	// PhaseRestoring restores one backup set.
	PhaseRestoring
	// PhaseDeleting deletes one backup set by hand (core spec 9.1).
	PhaseDeleting
)

// Progress describes the step a running operation is working on.
type Progress struct {
	// Step is what is being done, e.g. "Backing up", "Restoring",
	// "Verifying".
	Step string
	// Item is the backup directory the step works on.
	Item string
	// Done and Total count bytes. Total is an estimate and 0 when unknown;
	// Done can end slightly below or above it.
	Done, Total int64
	// Written is the size of the backup set a backup step wrote, in its last
	// report; 0 before, and for other operations.
	Written int64
	// Set is the backup set a backup step writes, as the step decided it: a
	// differential the plan named becomes a full backup (DiffNumber 0) when
	// its full backup can't be used. Zero for other operations.
	Set naming.BackupEntry
	// MakingRoom is set while the keys are unlocked or created with more
	// memory than is free: Windows makes room, which takes a few seconds.
	MakingRoom bool
	// Phase is the part of the operation; Index and Count are the position
	// of Item in it (1 of 3), both 0 when the phase has no items.
	Phase        Phase
	Index, Count int
	// StepDone and StepTotal count the bytes of the whole phase, all its
	// items (GUI spec BR-1); StepTotal is 0 when the sizes of the items
	// aren't known before the phase starts.
	StepDone, StepTotal int64
}

// Fraction returns Done/Total clamped to [0, 1], or -1 when Total is
// unknown.
func (p Progress) Fraction() float64 {
	if p.Total <= 0 {
		return -1
	}
	f := float64(p.Done) / float64(p.Total)
	switch {
	case f < 0:
		return 0
	case f > 1:
		return 1
	}
	return f
}

// StepFraction returns StepDone/StepTotal clamped to [0, 1], or Fraction
// when the phase's total is unknown.
func (p Progress) StepFraction() float64 {
	if p.StepTotal <= 0 {
		return p.Fraction()
	}
	return min(max(float64(p.StepDone)/float64(p.StepTotal), 0), 1)
}

// ProgressReporter receives the progress of running operations.
type ProgressReporter interface {
	// Progress is called from a background goroutine several times per
	// second while a step runs, and once when it ends. It must return
	// quickly.
	Progress(p Progress)
}
