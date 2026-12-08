package main

import (
	"strings"
	"testing"
)

func Test1(t *testing.T) {
	in := `
[9] [*9] [/2] [1->9] [oct] [bksp]
`

	expected := 4268

	if res := solve1(strings.TrimSpace(in)); res != expected {
		t.Errorf("\nsolve1() failed!\nexpected: %v\nactual: %v", expected, res)
	}
}

func Test2(t *testing.T) {
	in := `
[9] [*9] [/2] [1->9] [oct] [bksp]
`

	expected := 35332647

	if res := solve2(strings.TrimSpace(in)); res != expected {
		t.Errorf("\nsolve2() failed!\nexpected: %v\nactual:%v", expected, res)
	}
}
