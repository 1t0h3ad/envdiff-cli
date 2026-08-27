// Package main implements envdiff, a small tool that compares two captured
// environment files and reports which keys were added, removed or changed.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// ParseError describes a line that is not a KEY=VALUE pair.
type ParseError struct {
	Line int
	Text string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("line %d: not a KEY=VALUE pair: %q", e.Line, e.Text)
}

// ParseFile opens path and passes the reader to Parse.
func ParseFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Parse(f)
}

// Parse reads KEY=VALUE lines. Blank lines and lines starting with '#'
// are skipped, and a leading "export " is stripped so files pasted from
// a shell session compare cleanly. When a key repeats, the last value
// wins, which is what a shell ends up with after sourcing the file.
func Parse(r io.Reader) (map[string]string, error) {
	values := make(map[string]string)
	scanner := bufio.NewScanner(r)
	line := 0
	for scanner.Scan() {
		line++
		raw := scanner.Text()
		text := strings.TrimSpace(raw)
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		text = strings.TrimPrefix(text, "export ")
		key, value, ok := strings.Cut(text, "=")
		if !ok {
			return nil, &ParseError{Line: line, Text: raw}
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return nil, &ParseError{Line: line, Text: raw}
		}
		values[key] = unquote(strings.TrimSpace(value))
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return values, nil
}

// unquote removes one pair of matching single or double quotes.
func unquote(value string) string {
	if len(value) < 2 {
		return value
	}
	first, last := value[0], value[len(value)-1]
	if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
		return value[1 : len(value)-1]
	}
	return value
}
