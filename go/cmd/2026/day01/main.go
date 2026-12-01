package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/0xdsqr/aoc/go/internal/input"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "usage: day01 <input-file>")
		os.Exit(1)
	}

	counts := make(map[int]int)
	for _, line := range input.MustReadLines(os.Args[1]) {
		counts[input.MustAtoi(line)]++
	}

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Or(
			cmp.Compare(counts[b], counts[a]),
			cmp.Compare(b, a),
		)
	})

	fmt.Println("Part One:", product(keys[:3]))
	fmt.Println("Part Two:", product(keys[len(keys)-3:]))
}

func product(nums []int) int {
	total := 1
	for _, n := range nums {
		total *= n
	}
	return total
}
