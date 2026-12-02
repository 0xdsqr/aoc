package input

import (
	"bufio"
	"io"
	"os"
	"strconv"
	"strings"
)

/*func MustReadLines(path string) []string {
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
}*/

func MustReadLine(path string) string {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	b, err := io.ReadAll(file)
	if err != nil {
		panic(err)
	}
	return strings.TrimRight(string(b), "\r\n")
}

func MustReadLines(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	sc := bufio.NewScanner(file)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}

	if sc.Err() != nil {
		panic(sc.Err())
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
