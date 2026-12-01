package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/mtratsiuk/adventofcode/gotils"
	"go.spris.dev/x"
)

func main() {
	in := gotils.ReadInput("01_dusty_shed")

	fmt.Println(solve1(in))
	fmt.Println(solve2(in))
}

func solve1(in string) int {
	sum := 1

	counts := x.Iter(strings.Split(in, "\n")).
		Map(x.MustInt).
		Fold(make(map[int]int, 0), func(r map[int]int, c int) map[int]int {
			r[c] += 1
			return r
		})

	topThreeCounts := slices.Sorted(maps.Values(counts))[len(counts)-3:]

	for k, v := range counts {
		if slices.Contains(topThreeCounts, v) {
			sum *= k
		}
	}

	return sum
}

func solve2(in string) int {
	sum := 1

	counts := x.Iter(strings.Split(in, "\n")).
		Map(x.MustInt).
		Fold(make(map[int]int, 0), func(r map[int]int, c int) map[int]int {
			r[c] += 1
			return r
		})

	bottomThreeCounts := slices.Sorted(maps.Values(counts))[0:3]

	for k, v := range counts {
		if slices.Contains(bottomThreeCounts, v) {
			sum *= k
		}
	}

	return sum
}
