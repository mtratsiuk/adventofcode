package main

import (
	"strings"
	"testing"
)

func Test1(t *testing.T) {
	in := `
rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
`

	expected := 16

	if res := solve1(strings.TrimSpace(in)); res != expected {
		t.Errorf("\nsolve1() failed!\nexpected: %v\nactual: %v", expected, res)
	}
}

func Test12(t *testing.T) {
	tests := []struct {
		in  string
		out int
	}{
		{in: "rgbrgbrgbr", out: 3},
		{in: "?rv", out: 2},
		{in: "o??v???y", out: 5},
		{in: "??bg?v??", out: 4},
		{in: "??b?????", out: 1},
		{in: "???", out: 1},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := solve1(tt.in); got != tt.out {
				t.Errorf("solve1(%q) = %v; want %v", tt.in, got, tt.out)
			}
		})
	}
}

func TestFindMinPatternSize(t *testing.T) {
	tests := []struct {
		in  string
		out int
	}{
		{in: "rgbrgbrgbr", out: 3},
		{in: "ovyvoovy", out: 5},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := FindMinPatternSize(tt.in); got != tt.out {
				t.Errorf("FindMinPatternSize(%q) = %v; want %v", tt.in, got, tt.out)
			}
		})
	}
}

func Test2(t *testing.T) {
	in := `
rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r
`

	expected := 16

	if res := solve2(strings.TrimSpace(in)); res != expected {
		t.Errorf("\nsolve2() failed!\nexpected: %v\nactual:%v", expected, res)
	}
}
