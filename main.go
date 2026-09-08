// Command envdiff compares two captured environment files.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const usage = `usage: envdiff --left a.env --right b.env [--same] [--quiet]

Compare two captured environment files and report the differences.
`

// run parses args, writes the report to stdout and returns an exit code:
// 0 when the files agree, 1 when they differ, 2 for usage errors.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("envdiff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	left := fs.String("left", "", "baseline env file")
	right := fs.String("right", "", "env file to compare against")
	showSame := fs.Bool("same", false, "also print keys that match")
	quiet := fs.Bool("quiet", false, "print the summary line only")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *left == "" || *right == "" {
		fmt.Fprint(stderr, usage)
		return 2
	}
	leftValues, err := ParseFile(*left)
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return 2
	}
	rightValues, err := ParseFile(*right)
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return 2
	}
	changes := Diff(leftValues, rightValues)
	if !*quiet {
		WriteText(stdout, changes, *showSame)
	}
	s := Summarize(changes)
	fmt.Fprintf(stdout, "%d added, %d removed, %d changed, %d unchanged\n",
		s.Added, s.Removed, s.Changed, s.Same)
	if s.Total() > 0 {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
