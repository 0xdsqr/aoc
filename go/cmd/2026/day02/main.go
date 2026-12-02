package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/0xdsqr/aoc/go/internal/input"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "usage: day01 <input-file>")
		os.Exit(1)
	}
	waypoints := []string{"r", "o", "y", "g", "b", "v"}
	program := input.MustReadLine(os.Args[1])

	fmt.Println("Part One:", partOne(waypoints, program))
	fmt.Println("Part Two:", partTwo(waypoints, program))
}

func partTwo(waypoints []string, program string) int {
	colors := make(map[string]int)
	for color := range strings.SplitSeq(program, "") {
		colors[color]++
	}
	moves := 0
	position := 0
	total := 0
	for moves < len(program) {
		look := position
		for i := range len(waypoints) {
			if colors[waypoints[look]] > 0 {
				colors[waypoints[look]]--
				position = look
				moves++
				total += len(waypoints) - i
				break
			}
			look = (look - 1 + len(waypoints)) % len(waypoints)
		}
	}
	return total
}

func partOne(waypoints []string, program string) int {
	position := 0
	count := 0
	for color := range strings.SplitSeq(program, "") {
		found := false
		for !found {
			position = (position + 1) % len(waypoints)
			count++
			if color == waypoints[position] {
				found = true
			}
		}
	}

	return count
}

const order = "roygbv"

func partOneFast(program string) int {
	n := len(order)
	position, total := 0, 0
	for i := 0; i < len(program); i++ {
		target := strings.IndexByte(order, program[i])
		d := (target - position + n) % n
		if d == 0 {
			d = n // already on that colour: full lap
		}
		total += d
		position = target
	}
	return total
}

func partTwoFast(program string) int {
	n := len(order)
	var counts [6]int
	for i := 0; i < len(program); i++ {
		counts[strings.IndexByte(order, program[i])]++
	}

	position, total, left := 0, 0, len(program)
	for left > 0 {
		for back := range n {
			look := (position - back + n) % n
			k := counts[look]
			if k == 0 {
				continue
			}
			// first one is (n - back) away, every one after that is a full lap
			total += (n - back) + n*(k-1)
			counts[look] = 0
			left -= k
			position = look
			break
		}
	}
	return total
}
