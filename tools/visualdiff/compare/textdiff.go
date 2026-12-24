package compare

import (
	"fmt"
	"strings"
)

// diffContext is the number of unchanged lines shown around a change.
const diffContext = 2

// UnifiedDiff returns the lines of a and b that differ, "-" for A and "+"
// for B, with diffContext unchanged lines around each change ("  "), and
// "@@ line n" at the start of each hunk; "" when a equals b.
func UnifiedDiff(a, b string) string {
	if a == b {
		return ""
	}
	ops := diffLines(lines(a), lines(b))
	// Keep the changes and diffContext lines around each.
	keep := make([]bool, len(ops))
	for k, o := range ops {
		if o.kind == ' ' {
			continue
		}
		for c := max(k-diffContext, 0); c <= min(k+diffContext, len(ops)-1); c++ {
			keep[c] = true
		}
	}
	var out strings.Builder
	for k, o := range ops {
		if !keep[k] {
			continue
		}
		if k == 0 || !keep[k-1] {
			fmt.Fprintf(&out, "@@ line %d\n", o.line)
		}
		fmt.Fprintf(&out, "%c %s\n", o.kind, o.text)
	}
	return out.String()
}

// diffLine is a line of a comparison: ' ' in both, '-' only in A, '+' only
// in B.
type diffLine struct {
	kind byte
	text string
	line int // line in B (in A for '-'), from 1
}

// diffLines compares la and lb line by line. Structure snapshots are a few
// hundred lines, so a full LCS table is cheap.
func diffLines(la, lb []string) []diffLine {
	// lcs[i][j] is the length of the longest common subsequence of la[i:]
	// and lb[j:].
	lcs := make([][]int, len(la)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(lb)+1)
	}
	for i := len(la) - 1; i >= 0; i-- {
		for j := len(lb) - 1; j >= 0; j-- {
			if la[i] == lb[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}

	var ops []diffLine
	i, j := 0, 0
	for i < len(la) || j < len(lb) {
		switch {
		case i < len(la) && j < len(lb) && la[i] == lb[j]:
			ops = append(ops, diffLine{' ', la[i], j + 1})
			i, j = i+1, j+1
		case i < len(la) && (j == len(lb) || lcs[i+1][j] >= lcs[i][j+1]):
			// A's line first, as diff -u shows it.
			ops = append(ops, diffLine{'-', la[i], i + 1})
			i++
		default:
			ops = append(ops, diffLine{'+', lb[j], j + 1})
			j++
		}
	}
	return ops
}

// lines splits text into lines without the final empty one.
func lines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.TrimSuffix(text, "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}
