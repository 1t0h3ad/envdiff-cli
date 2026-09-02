package main

import (
	"fmt"
	"io"
	"sort"
)

// ChangeKind labels one row of the comparison report.
type ChangeKind string

// The four kinds of row a report can contain.
const (
	Added   ChangeKind = "added"
	Removed ChangeKind = "removed"
	Changed ChangeKind = "changed"
	Same    ChangeKind = "same"
)

// Change is a single key seen in one or both files.
type Change struct {
	Key   string
	Kind  ChangeKind
	Left  string
	Right string
}

// Diff compares left and right and returns one Change per key, sorted
// by key so the output is stable between runs.
func Diff(left, right map[string]string) []Change {
	keys := make([]string, 0, len(left)+len(right))
	for key := range left {
		keys = append(keys, key)
	}
	for key := range right {
		if _, ok := left[key]; !ok {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	changes := make([]Change, 0, len(keys))
	for _, key := range keys {
		lv, lok := left[key]
		rv, rok := right[key]
		switch {
		case !lok:
			changes = append(changes, Change{Key: key, Kind: Added, Right: rv})
		case !rok:
			changes = append(changes, Change{Key: key, Kind: Removed, Left: lv})
		case lv != rv:
			changes = append(changes, Change{Key: key, Kind: Changed, Left: lv, Right: rv})
		default:
			changes = append(changes, Change{Key: key, Kind: Same, Left: lv, Right: rv})
		}
	}
	return changes
}

// Summary counts how many keys fell into each kind.
type Summary struct {
	Added   int
	Removed int
	Changed int
	Same    int
}

// Summarize tallies the change kinds.
func Summarize(changes []Change) Summary {
	var s Summary
	for _, c := range changes {
		switch c.Kind {
		case Added:
			s.Added++
		case Removed:
			s.Removed++
		case Changed:
			s.Changed++
		default:
			s.Same++
		}
	}
	return s
}

// Total reports how many keys differ in any way.
func (s Summary) Total() int {
	return s.Added + s.Removed + s.Changed
}

// WriteText renders the report in a diff-like text format. Rows whose
// kind is Same are skipped unless showSame is set.
func WriteText(w io.Writer, changes []Change, showSame bool) {
	for _, c := range changes {
		switch c.Kind {
		case Added:
			fmt.Fprintf(w, "+ %s=%s\n", c.Key, c.Right)
		case Removed:
			fmt.Fprintf(w, "- %s=%s\n", c.Key, c.Left)
		case Changed:
			fmt.Fprintf(w, "~ %s: %s -> %s\n", c.Key, c.Left, c.Right)
		default:
			if showSame {
				fmt.Fprintf(w, "  %s=%s\n", c.Key, c.Left)
			}
		}
	}
}
