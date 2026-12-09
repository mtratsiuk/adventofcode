package main

import (
	"strings"
	"testing"
)

func Test1(t *testing.T) {
	in := `
7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

	expected := 6

	if _, res := solve1(strings.TrimSpace(in), 0, 0); res != expected {
		t.Errorf("\nsolve1() failed!\nexpected: %v\nactual: %v", expected, res)
	}
}
