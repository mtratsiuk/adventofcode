package main

import (
	"strings"
	"testing"
)

func Test1(t *testing.T) {
	in := `
#####
#####
#####
#####
#####
`

	expected := 30

	if res := solve1(strings.TrimSpace(in)); res != expected {
		t.Errorf("\nsolve1() failed!\nexpected: %v\nactual: %v", expected, res)
	}
}

func Test12(t *testing.T) {
	in := `
#...#
.....
.....
.....
#...#
`

	expected := 1

	if res := solve1(strings.TrimSpace(in)); res != expected {
		t.Errorf("\nsolve1() failed!\nexpected: %v\nactual: %v", expected, res)
	}
}

func Test2(t *testing.T) {
	in := `
#######
#######
#######
#######
#######
#######
#######
`

	expected := 196

	if res := solve2(strings.TrimSpace(in)); res != expected {
		t.Errorf("\nsolve2() failed!\nexpected: %v\nactual:%v", expected, res)
	}
}

func Test22(t *testing.T) {
	in := `
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
`

	expected := 6

	if res := solve2(strings.TrimSpace(in)); res != expected {
		t.Errorf("\nsolve2() failed!\nexpected: %v\nactual:%v", expected, res)
	}
}

func Test23(t *testing.T) {
	in := `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
`

	expected := 6

	if res := solve2(strings.TrimSpace(in)); res != expected {
		t.Errorf("\nsolve2() failed!\nexpected: %v\nactual:%v", expected, res)
	}
}

func Test24(t *testing.T) {
	in := `
#.###
.##.#
##.##
.#.#.
.##.#
`

	expected := 5

	if res := solve2(strings.TrimSpace(in)); res != expected {
		t.Errorf("\nsolve2() failed!\nexpected: %v\nactual:%v", expected, res)
	}
}
