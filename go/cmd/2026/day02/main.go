package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/0xdsqr/aoc/go/internal/input"
)

const order = "roygbv"

func main() {
	if len(os.Args) < 2 || len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "usage: day01 <input-file>")
		os.Exit(1)
	}
	program := input.MustReadLine(os.Args[1])

	fmt.Println("Part One:", partOne(program))
	fmt.Println("Part Two:", partTwo(program))
}

func partOne(program string) int {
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

func partTwo(program string) int {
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
