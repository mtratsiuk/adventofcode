package main

import (
	"fmt"
	"strings"

	"github.com/mtratsiuk/adventofcode/gotils"
)

func main() {
	in := gotils.ReadInput("04_perilous_pier")

	fmt.Println(solve1(in))
	fmt.Println(solve2(in))
}

func solve1(in string) int {
	sum := 0

	for barcode := range strings.SplitSeq(in, "\n") {
		sum += FindMinPatternSize(barcode)
	}

	return sum
}

func solve2(in string) int {
	barcode := strings.ReplaceAll(in, "\n", "")
	return FindMinPatternSize(barcode)
}

func FindMinPatternSize(barcode string) int {
outer:
	for size := 1; size <= len(barcode); size += 1 {
		pattern := gotils.Make1d(size, wildcardColor)

		for i := 0; i < len(barcode); i += 1 {
			left := barcode[i]
			right := pattern[i%len(pattern)]

			if left == wildcardColor {
				continue
			}

			if right != wildcardColor && left != right {
				continue outer
			}

			pattern[i%len(pattern)] = left
		}

		return size
	}

	return len(barcode)
}

const wildcardColor = byte('?')
