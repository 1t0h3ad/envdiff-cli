package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseSkipsBlanksAndComments(t *testing.T) {
	input := "# a comment\n\nA=1\n  B = two  \n"
	got, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got["A"] != "1" || got["B"] != "two" {
		t.Fatalf("unexpected values: %#v", got)
	}
}

func TestParseStripsExportAndQuotes(t *testing.T) {
	input := "export PATH=\"/usr/bin:/bin\"\nSHELL='bash'\n"
	got, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got["PATH"] != "/usr/bin:/bin" {
		t.Errorf("PATH = %q", got["PATH"])
	}
	if got["SHELL"] != "bash" {
		t.Errorf("SHELL = %q", got["SHELL"])
	}
}

func TestParseRejectsBadLine(t *testing.T) {
	_, err := Parse(strings.NewReader("A=1\nnot a pair\n"))
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("error should name the line: %v", err)
	}
}

func TestParseKeepsLastDuplicate(t *testing.T) {
	got, err := Parse(strings.NewReader("A=1\nA=2\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got["A"] != "2" {
		t.Fatalf("A = %q, want 2", got["A"])
	}
}

func TestDiffClassifiesKeys(t *testing.T) {
	left := map[string]string{"A": "1", "B": "2", "C": "3"}
	right := map[string]string{"A": "1", "B": "9", "D": "4"}
	changes := Diff(left, right)
	if len(changes) != 4 {
		t.Fatalf("got %d changes, want 4", len(changes))
	}
	kinds := make(map[string]ChangeKind, len(changes))
	for _, c := range changes {
		kinds[c.Key] = c.Kind
	}
	if kinds["A"] != Same || kinds["B"] != Changed || kinds["C"] != Removed || kinds["D"] != Added {
		t.Fatalf("unexpected kinds: %#v", kinds)
	}
}

func TestRunReportsDifferences(t *testing.T) {
	dir := t.TempDir()
	left := filepath.Join(dir, "left.env")
	right := filepath.Join(dir, "right.env")
	if err := os.WriteFile(left, []byte("A=1\nB=2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(right, []byte("A=1\nB=3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"--left", left, "--right", right}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stdout.String(), "~ B: 2 -> 3") {
		t.Fatalf("missing changed row: %q", stdout.String())
	}
}

func TestRunMissingFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--left", "a.env"}, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage:") {
		t.Fatalf("expected usage text, got %q", stderr.String())
	}
}
