package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

type diffEntry struct {
	Status string `json:"status"`
	Old    string `json:"old,omitempty"`
	New    string `json:"new,omitempty"`
}

var secretPattern = regexp.MustCompile(`(?i)(password|passwd|secret|token|api[_-]?key|private[_-]?key)(\s*[:=]\s*)[^\s#]+`)
var quotedSecretPattern = regexp.MustCompile(`(?i)("(?:password|passwd|secret|token|api[_-]?key|private[_-]?key)"\s*:\s*")[^"]*(")`)

func maskSecrets(line string) string {
	line = quotedSecretPattern.ReplaceAllString(line, `${1}***${2}`)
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

func normalizeConfig(path string, data []byte) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".json" && ext != ".yaml" && ext != ".yml" {
		return string(data), nil
	}
	var value any
	if ext == ".json" {
		if err := json.Unmarshal(data, &value); err != nil {
			return "", fmt.Errorf("parse %s: %w", path, err)
		}
	} else if err := yaml.Unmarshal(data, &value); err != nil {
		return "", fmt.Errorf("parse %s: %w", path, err)
	}
	normalized, err := json.MarshalIndent(normalizeValue(value), "", "  ")
	if err != nil {
		return "", fmt.Errorf("normalize %s: %w", path, err)
	}
	return string(normalized), nil
}

func normalizeValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(typed))
		for key, item := range typed {
			result[key] = normalizeValue(item)
		}
		return result
	case map[any]any:
		result := make(map[string]any, len(typed))
		for key, item := range typed {
			result[fmt.Sprint(key)] = normalizeValue(item)
		}
		return result
	case []any:
		for index, item := range typed {
			typed[index] = normalizeValue(item)
		}
	}
	return value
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
	leftText, err := normalizeConfig(flag.Arg(0), left)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	rightText, err := normalizeConfig(flag.Arg(1), right)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *jsonOutput {
		if err := json.NewEncoder(os.Stdout).Encode(diffEntries(leftText, rightText)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	for _, line := range diffLines(leftText, rightText) {
		fmt.Println(maskSecrets(line))
	}
}
