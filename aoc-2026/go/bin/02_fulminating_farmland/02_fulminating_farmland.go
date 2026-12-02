package main

import (
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/mtratsiuk/adventofcode/gotils"
)

func main() {
	in := gotils.ReadInput("02_fulminating_farmland")

	fmt.Println(solve1(in))
	fmt.Println(solve2(in))
}

func solve1(in string) int {
	sum := 0

	points := slices.Concat([]string{"r"}, strings.Split(in, ""))

	for i := range points {
		if i == 0 {
			continue
		}

		sum += GetWaypointDistance(rune(points[i-1][0]), rune(points[i][0]))
	}

	return sum
}

func solve2(in string) int {
	sum := 0
	waypointCounts := make(map[rune]int, 0)

	for w := range strings.SplitSeq(in, "") {
		waypointCounts[rune(w[0])] += 1
	}

	from := 'r'

	for len(waypointCounts) > 0 {
		for to := range GetFurthestWaypointOptions(from) {
			if waypointCounts[to] > 0 {
				waypointCounts[to] -= 1
				if waypointCounts[to] == 0 {
					delete(waypointCounts, to)
				}

				sum += GetWaypointDistance(from, to)
				from = to
				break
			}
		}
	}

	return sum
}

var waypoints = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func GetWaypointIndex(point rune) int {
	return slices.Index(waypoints, point)
}

func GetWaypointDistance(from, to rune) int {
	fromIdx := GetWaypointIndex(from)
	toIdx := GetWaypointIndex(to)

	distance := gotils.Abs(toIdx - fromIdx)

	if toIdx <= fromIdx {
		distance = len(waypoints) - distance
	}

	return distance
}

func GetFurthestWaypointOptions(point rune) iter.Seq[rune] {
	return func(yield func(rune) bool) {
		for i := 0; i < len(waypoints); i += 1 {
			idx := GetWaypointIndex(point) - i

			if idx < 0 {
				idx = len(waypoints) + idx
			}

			if !yield(waypoints[idx]) {
				return
			}
		}
	}
}
