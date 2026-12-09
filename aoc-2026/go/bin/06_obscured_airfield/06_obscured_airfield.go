package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/mtratsiuk/adventofcode/gotils"
	"go.spris.dev/x"
)

func main() {
	in := gotils.ReadInput("06_obscured_airfield")

	_, middle := solve1(in, 0, 0)
	fmt.Println(middle)
	fmt.Println(solve2(in))
}

func solve1(in string, corner, orientation int) ([][]int, int) {
	lights := make(map[int][]int, 0)
	used := gotils.NewSet[int]()

	for line := range strings.SplitSeq(in, "\n") {
		from, tos, ok := strings.Cut(line, "-")
		x.Assert(ok, "unexpected line content")

		tosSlice := x.Iter(strings.Split(tos, ",")).Map(x.MustInt).Collect()
		fr := x.MustInt(from)
		lights[fr] = append(lights[fr], tosSlice...)

		for _, to := range tosSlice {
			if !slices.Contains(lights[to], fr) {
				lights[to] = append(lights[to], fr)
			}
		}
	}

	size := int(math.Sqrt(float64(len(lights))))
	grid := gotils.Make2d(size, size, 0)

	corners := x.IterSeq(maps.Keys(lights)).Filter(func(i int) bool { return len(lights[i]) == 2 }).Collect()
	slices.Sort(corners)
	leftTop := corners[corner]

	grid[0][0] = leftTop

	if orientation == 0 {
		grid[0][1] = lights[leftTop][0]
		grid[1][0] = lights[leftTop][1]
	} else {
		grid[0][1] = lights[leftTop][1]
		grid[1][0] = lights[leftTop][0]
	}

	used.Add(leftTop)
	used.Add(lights[leftTop][0])
	used.Add(lights[leftTop][1])

	commonUnusedLight := func(a, b int) int {
		common := intersect(lights[a], lights[b])

		for _, v := range common {
			if !used.Has(v) {
				return v
			}
		}

		panic("unreachable")
	}

	unusedLight := func(v int) int {
		cs := lights[v]

		for _, v := range cs {
			if !used.Has(v) {
				return v
			}
		}

		panic("unreachable")
	}

	// Fill first two rows
	for i := range size {
		x := i + 1
		y := 1

		grid[y][x] = commonUnusedLight(grid[y][x-1], grid[y-1][x])
		used.Add(grid[y][x])

		x += 1
		y -= 1

		if x >= size {
			break
		}

		grid[y][x] = unusedLight(grid[y][x-1])
		used.Add(grid[y][x])
	}

	// Fill the rest
	for y := range size - 2 {
		y += 2

		for x := range size {
			grid[y][x] = unusedLight(grid[y-1][x])
			used.Add(grid[y][x])
		}
	}

	return grid, grid[size/2][size/2]
}

func solve2(in string) string {
	for corner := range 4 {
		for orientation := range 2 {
			grid, _ := solve1(in, corner, orientation)
			size := len(grid)

			xdiffs := make([]int, 4)
			ydiffs := make([]int, 4)
			xshifts := []int{0, 47, 29, 56}
			yshifts := []int{0, 30, 59, 35}

			tx, ty := -1, -1

			for y := range size {
				for x := range size {
					id := grid[y][x]

					if id <= 3 && id > 0 {
						xdiffs[id] = xshifts[id] - x
						ydiffs[id] = yshifts[id] - y
					}

					if id == 2026 {
						tx, ty = x, y
					}
				}
			}

			if xdiffs[1] == xdiffs[2] &&
				xdiffs[2] == xdiffs[3] &&
				ydiffs[1] == ydiffs[2] &&
				ydiffs[2] == ydiffs[3] {
				return fmt.Sprintf("%v,%v", tx+xdiffs[1], ty+ydiffs[1])
			}
		}
	}

	return ""
}

func intersect(a, b []int) []int {
	res := make([]int, 0)

	for _, v := range a {
		if slices.Contains(b, v) {
			res = append(res, v)
		}
	}

	return res
}
