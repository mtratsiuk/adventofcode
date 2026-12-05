package gotils

import "strings"

type StringGrid struct {
	Grid          []string
	Width, Height int
}

func NewStringGrid(in string) StringGrid {
	grid := strings.Split(in, "\n")
	width, height := len(grid[0]), len(grid)
	return StringGrid{grid, width, height}
}
