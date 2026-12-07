package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/0xdsqr/aoc/go/internal/input"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: day04 <input-file>")
		os.Exit(1)
	}
	lines := input.MustReadLines(os.Args[1])

	fmt.Println("Part One:", partOne(lines))
	fmt.Println("Part Two:", partTwo(lines))
}

func partOne(lines []string) int {
	count := 0
	for _, barcode := range lines {
		count += works(barcode)
	}
	return count
}

func partTwo(lines []string) int {
	return works(strings.Join(lines, ""))
}

func works(barcode string) int {
	for p := 1; ; p++ {
		slots := make([]string, p)
		ok := true
		for idx, item := range barcode {
			col := idx % p
			if string(item) == "?" {
				continue
			}
			if string(slots[col]) == "" {
				slots[col] = string(item)
			} else {
				if string(slots[col]) != string(item) {
					ok = false
					break
				}
			}
		}
		if ok {
			return p
		}
	}
}
