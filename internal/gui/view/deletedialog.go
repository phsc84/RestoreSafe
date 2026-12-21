package view

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/workflow/health"
	"github.com/phsc84/restoresafe/internal/workflow/plan"
)

// DeleteFolder is a folder the Delete window lists, with its sets in the
// order they are deleted (figure 7.4).
type DeleteFolder struct {
	Name string
	Rows []DeleteRow
}

// DeleteRow is a set the Delete window lists.
type DeleteRow struct {
	Badge Badge
	Date  string
	Size  string
	// Extra is "needs the full backup" for a set of another run that goes
	// with its full backup, "" for a selected set.
	Extra string
}

// DeleteDialog is the Delete window (GUI spec BK-10).
type DeleteDialog struct {
	Heading string
	// Why says why the differentials of later runs that are marked go too;
	// "" when there are none.
	Why     string
	Folders []DeleteFolder
	Total   string
	Hidden  string
	Note    string
	// Label asks for Word, the chain ID of the first row.
	Label, Word string

	// Sets are the selected sets and List the sets deleted, in order: what
	// Delete passes to the workflow, which deletes only that list.
	Sets []naming.BackupEntry
	List []catalog.SetInfo
	// What names the backup for the result, Alone is set for an incomplete
	// set; Bytes is the size of List.
	What  string
	Alone bool
	Bytes int64
}

// DeleteDialogOf computes the Delete window for the selection bar from the
// snapshot s; ok is false when there is nothing to delete.
func DeleteDialogOf(s *health.Snapshot, bar ActionBar, now time.Time) (d DeleteDialog, ok bool) {
	if s == nil {
		return d, false
	}
	switch {
	case bar.DeleteRun != "":
		for _, info := range s.Sets {
			if info.Complete() && naming.BackupID(info.Header.RunID) == bar.DeleteRun {
				d.Sets = append(d.Sets, info.Entry)
			}
		}
		slices.SortFunc(d.Sets, func(a, b naming.BackupEntry) int { return strings.Compare(a.DirectoryName, b.DirectoryName) })
		d.What = bar.What
		d.Heading = fmt.Sprintf(deleteHeading, bar.What)
		switch {
		case bar.Hidden == 1:
			d.Hidden = deleteHiddenOne
		case bar.Hidden > 1:
			d.Hidden = fmt.Sprintf(deleteHidden, bar.Hidden)
		}
	case bar.DeleteSet != "":
		for _, info := range s.Sets {
			if info.Entry.String() == bar.DeleteSet {
				d.Sets = []naming.BackupEntry{info.Entry}
			}
		}
		d.What, d.Alone = bar.DeleteSet, true
		d.Heading = fmt.Sprintf(deleteHeadingAlone, bar.DeleteSet)
	}
	if len(d.Sets) == 0 {
		return d, false
	}
	list, err := plan.Deletion(d.Sets, s.Sets)
	if err != nil || len(list) == 0 {
		return d, false
	}
	d.List = list

	selected := make(map[naming.BackupEntry]bool, len(d.Sets))
	for _, e := range d.Sets {
		selected[e] = true
	}
	extra := 0 // differentials of later runs
	folder := map[string]int{}
	for _, info := range list {
		row := DeleteRow{Badge: badgeOf(info.Entry), Date: baseDay(info.Entry, now), Size: Size(info.SizeBytes)}
		if !selected[info.Entry] {
			row.Extra = deleteNeedsFull
			extra++
		}
		name := info.Entry.DirectoryName
		i, seen := folder[name]
		if !seen {
			i = len(d.Folders)
			folder[name] = i
			d.Folders = append(d.Folders, DeleteFolder{Name: name})
		}
		d.Folders[i].Rows = append(d.Folders[i].Rows, row)
		d.Bytes += info.SizeBytes
	}
	switch {
	case extra == 1:
		d.Why = deleteWhyOne
	case extra > 1:
		d.Why = fmt.Sprintf(deleteWhy, extra)
	}
	d.Total = fmt.Sprintf(deleteTotal, plural(len(list), backupOne, backupMany), Size(d.Bytes))
	d.Note = deleteNote
	d.Word = string(list[0].Entry.ChainID)
	d.Label = fmt.Sprintf(deleteLabel, d.Word)
	return d, true
}

// Matches reports whether typed is the word the window asks for: any case,
// without the spaces around it.
func (d DeleteDialog) Matches(typed string) bool {
	return d.Word != "" && strings.EqualFold(strings.TrimSpace(typed), d.Word)
}
