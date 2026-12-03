package input

import (
	"bufio"
	"io"
	"os"
	"strconv"
	"strings"
)

func Lines(r io.Reader) ([]string, error) {
	var lines []string
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines, sc.Err()
}

func Line(r io.Reader) (string, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(b), "\r\n"), nil
}

func ReadLines(path string) ([]string, error) { return withFile(path, Lines) }
func ReadLine(path string) (string, error)    { return withFile(path, Line) }

func MustReadLines(path string) []string { return must(ReadLines(path)) }
func MustReadLine(path string) string    { return must(ReadLine(path)) }

func withFile[T any](path string, fn func(io.Reader) (T, error)) (T, error) {
	f, err := os.Open(path)
	if err != nil {
		var zero T
		return zero, err
	}
	defer f.Close()
	return fn(f)
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func MustAtoi(s string) int {
	return must(strconv.Atoi(strings.TrimSpace(s)))
}
