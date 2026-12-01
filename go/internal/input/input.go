package input

import (
	"os"
	"strconv"
	"strings"
)

func MustReadLines(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	var lines []string
	for line := range strings.Lines(string(data)) {
		line := strings.TrimRight(line, "\r\n")
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}

	return lines
}

func MustAtoi(input string) int {
	v, err := strconv.Atoi(input)
	if err != nil {
		panic(err)
	}
	return v
}
