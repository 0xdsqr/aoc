package main

import (
	"fmt"
	"os"

	"github.com/0xdsqr/aoc/go/internal/input"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "usage: day01 <input-file>")
		os.Exit(1)
	}
	lines := input.MustReadLines(os.Args[1])

	fmt.Println("Part One:", partOne(lines))
	fmt.Println("Part Two:", partTwo(lines))
}

func partTwo(lines []string) int {
	count := 0
	for r, line := range lines {
		for c := range len(line) {
			if line[c] != '#' {
				continue
			}

			for down := 0; r+down < len(lines); down++ {
				for right := 1; c+right < len(line); right++ {
					br, bc := r+down, c+right
					if lines[br][bc] != '#' {
						continue
					}
					cr, cc := br+right, bc-down
					dr, dc := r+right, c-down
					// C is always below D and right of D, so these two checks cover both
					if cr >= len(lines) || dc < 0 {
						continue
					}
					if lines[cr][cc] == '#' && lines[dr][dc] == '#' {
						count++
					}
				}
			}
		}
	}

	return count
}

func partOne(lines []string) int {
	count := 0
	for r, line := range lines {
		for c := range len(line) {
			if line[c] == '#' {
				right := c + 1
				for right < len(line) {
					if line[right] == '#' {
						size := right - c
						bottom := r + size
						if bottom < len(lines) {
							bottomLeft, bottomRight := lines[bottom][c], lines[bottom][right]
							if bottomLeft == '#' && bottomRight == '#' {
								count++
							}
						}
					}
					right++
				}
			}
		}
	}
	return count
}
