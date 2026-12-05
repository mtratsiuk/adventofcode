package main

import (
	"fmt"

	"github.com/mtratsiuk/adventofcode/gotils"
	xx "go.spris.dev/x"
)

func main() {
	in := gotils.ReadInput("03_foggy_forest")

	fmt.Println(solve1(in))
	fmt.Println(solve2(in))
}

func solve1(in string) int {
	sum := 0
	sg := gotils.NewStringGrid(in)

	for y := range sg.Height {
		for x := range sg.Width {
			for i := range sg.Width - x {
				rect, ok := RectFromTopLeft(sg, gotils.NewPos2d(x, y), i+1)

				if !ok {
					break
				}

				if IsRect(rect) {
					sum += 1
				}
			}
		}
	}

	return sum
}

func solve2(in string) int {
	sum := 0
	sg := gotils.NewStringGrid(in)

	for y := range sg.Height {
		for x := range sg.Width {
			for i := range sg.Width - x {
				_, ok := RectFromTopLeft(sg, gotils.NewPos2d(x, y), i+1)

				if !ok {
					break
				}

				for j := range i + 1 {
					rect := RectFromTopLeftRotated(sg, gotils.NewPos2d(x, y), i+1, j)

					if IsRect(rect) {
						sum += 1
					}
				}
			}
		}
	}

	return sum
}

func RectFromTopLeft(sg gotils.StringGrid, pos gotils.Pos2d, size int) ([4]byte, bool) {
	var rect [4]byte

	rect[0] = sg.Grid[pos.Y][pos.X]

	pos = gotils.NewPos2d(pos.X+size, pos.Y)
	if pos.IsOutOfBounds(sg.Width, sg.Height) {
		return rect, false
	}
	rect[1] = sg.Grid[pos.Y][pos.X]

	pos = pos.Move(gotils.DirS.Scale(size))
	if pos.IsOutOfBounds(sg.Width, sg.Height) {
		return rect, false
	}
	rect[2] = sg.Grid[pos.Y][pos.X]

	pos = pos.Move(gotils.DirW.Scale(size))
	if pos.IsOutOfBounds(sg.Width, sg.Height) {
		return rect, false
	}
	rect[3] = sg.Grid[pos.Y][pos.X]

	return rect, true
}

func RectFromTopLeftRotated(sg gotils.StringGrid, pos gotils.Pos2d, size int, rotations int) [4]byte {
	var rect [4]byte

	cursorPos := pos.Move(gotils.DirE.Scale(rotations))
	rect[0] = sg.Grid[cursorPos.Y][cursorPos.X]

	pos = gotils.NewPos2d(pos.X+size, pos.Y)
	cursorPos = pos.Move(gotils.DirS.Scale(rotations))
	rect[1] = sg.Grid[cursorPos.Y][cursorPos.X]

	pos = pos.Move(gotils.DirS.Scale(size))
	cursorPos = pos.Move(gotils.DirW.Scale(rotations))
	rect[2] = sg.Grid[cursorPos.Y][cursorPos.X]

	pos = pos.Move(gotils.DirW.Scale(size))
	cursorPos = pos.Move(gotils.DirN.Scale(rotations))
	rect[3] = sg.Grid[cursorPos.Y][cursorPos.X]

	return rect
}

func IsRect(ps [4]byte) bool {
	return xx.Iter(ps[:]).Every(func(b byte) bool { return b == '#' })
}
