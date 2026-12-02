package main

import (
	"strings"
	"testing"
)

func Test1(t *testing.T) {
	type testCase struct {
		in  string
		out int
	}

	tests := []testCase{
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, testCase := range tests {
		if res := solve1(strings.TrimSpace(testCase.in)); res != testCase.out {
			t.Errorf("\nsolve1() failed!\nexpected: %v\nactual: %v", testCase.out, res)
		}
	}
}

func Test2(t *testing.T) {
	type testCase struct {
		in  string
		out int
	}

	tests := []testCase{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, testCase := range tests {
		if res := solve2(strings.TrimSpace(testCase.in)); res != testCase.out {
			t.Errorf("\nsolve1() failed!\nexpected: %v\nactual: %v", testCase.out, res)
		}
	}
}
