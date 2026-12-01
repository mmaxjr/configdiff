package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type diffEntry struct {
	Status string `json:"status"`
	Old    string `json:"old,omitempty"`
	New    string `json:"new,omitempty"`
}

var secretPattern = regexp.MustCompile(`(?i)(password|passwd|secret|token|api[_-]?key|private[_-]?key)(\s*[:=]\s*)[^\s#]+`)

func maskSecrets(line string) string {
	return secretPattern.ReplaceAllString(line, `${1}${2}***`)
}

func diffLines(left, right string) []string {
	oldLines := strings.Split(strings.ReplaceAll(left, "\r\n", "\n"), "\n")
	newLines := strings.Split(strings.ReplaceAll(right, "\r\n", "\n"), "\n")
	max := len(oldLines)
	if len(newLines) > max {
		max = len(newLines)
	}
	result := make([]string, 0)
	for index := 0; index < max; index++ {
		var oldLine, newLine string
		if index < len(oldLines) {
			oldLine = oldLines[index]
		}
		if index < len(newLines) {
			newLine = newLines[index]
		}
		switch {
		case oldLine == newLine:
			result = append(result, "  "+oldLine)
		case oldLine == "":
			result = append(result, "+ "+newLine)
		case newLine == "":
			result = append(result, "- "+oldLine)
		default:
			result = append(result, "- "+oldLine, "+ "+newLine)
		}
	}
	return result
}

func diffEntries(left, right string) []diffEntry {
	lines := diffLines(left, right)
	entries := make([]diffEntry, 0, len(lines))
	for index := 0; index < len(lines); index++ {
		line := lines[index]
		switch {
		case strings.HasPrefix(line, "- ") && index+1 < len(lines) && strings.HasPrefix(lines[index+1], "+ "):
			entries = append(entries, diffEntry{Status: "changed", Old: maskSecrets(strings.TrimPrefix(line, "- ")), New: maskSecrets(strings.TrimPrefix(lines[index+1], "+ "))})
			index++
		case strings.HasPrefix(line, "- "):
			entries = append(entries, diffEntry{Status: "removed", Old: maskSecrets(strings.TrimPrefix(line, "- "))})
		case strings.HasPrefix(line, "+ "):
			entries = append(entries, diffEntry{Status: "added", New: maskSecrets(strings.TrimPrefix(line, "+ "))})
		default:
			entries = append(entries, diffEntry{Status: "unchanged", Old: maskSecrets(strings.TrimPrefix(line, "  "))})
		}
	}
	return entries
}

func main() {
	jsonOutput := flag.Bool("json", false, "write structured JSON output")
	flag.Parse()
	if flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "usage: configdiff LEFT RIGHT")
		os.Exit(2)
	}
	left, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	right, err := os.ReadFile(flag.Arg(1))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *jsonOutput {
		if err := json.NewEncoder(os.Stdout).Encode(diffEntries(string(left), string(right))); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	for _, line := range diffLines(string(left), string(right)) {
		fmt.Println(maskSecrets(line))
	}
}
