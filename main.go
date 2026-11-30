package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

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

func main() {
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
	for _, line := range diffLines(string(left), string(right)) {
		fmt.Println(line)
	}
}
