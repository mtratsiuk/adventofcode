package gotils

import (
	"fmt"
	"iter"
	"math"
	"slices"
	"strconv"

	"golang.org/x/exp/constraints"
)

func MustParseInt(s string) int {
	r, err := strconv.Atoi(s)

	if err != nil {
		panic(fmt.Sprintf("ParseInt: %v", err))
	}

	return r
}

func Max[T Numeric](s []T) T {
	if len(s) == 0 {
		return T(math.NaN())
	}

	max := s[0]

	for _, cur := range s[1:] {
		if cur > max {
			max = cur
		}
	}

	return max
}

func Min[T Numeric](s []T) T {
	if len(s) == 0 {
		return T(math.NaN())
	}

	min := s[0]

	for _, cur := range s[1:] {
		if cur < min {
			min = cur
		}
	}

	return min
}

func Abs[T Numeric](v T) T {
	if v < 0 {
		return -v
	}

	return v
}

func Sum[T Numeric](s []T) (sum T) {
	for _, v := range s {
		sum += v
	}

	return
}

func Every[T any](s []T, f func(T) bool) bool {
	for _, v := range s {
		if !f(v) {
			return false
		}
	}

	return true
}

func Any[T any](s []T, f func(T) bool) bool {
	for _, v := range s {
		if f(v) {
			return true
		}
	}

	return false
}

func Count[T any](s []T, f func(T) bool) int {
	count := 0

	for _, v := range s {
		if f(v) {
			count += 1
		}
	}

	return count
}

func Gcd[T constraints.Integer](a, b T) T {
	for a != b {
		if a > b {
			a -= b
		} else {
			b -= a
		}
	}

	return a
}

func GcdAll[T constraints.Integer](arr []T) T {
	gcd := arr[0]

	for _, n := range arr[1:] {
		gcd = Gcd(gcd, n)
	}

	return gcd
}

func Lcm[T constraints.Integer](a, b T) T {
	return (a * b) / Gcd(a, b)
}

func LcmAll[T constraints.Integer](arr []T) T {
	lcm := arr[0]

	for _, n := range arr[1:] {
		lcm = Lcm(lcm, n)
	}

	return lcm
}

func Combine[T any](slices [][]T) [][]T {
	next := make([][]T, 0)

	for _, x := range slices[0] {
		next = append(next, []T{x})
	}

	for _, x := range slices[1:] {
		next = combine(next, x)
	}

	return next
}

func combine[T any](left [][]T, right []T) [][]T {
	res := make([][]T, 0)

	for _, l := range left {
		res = append(res, combineInner(l, right)...)
	}

	return res
}

func combineInner[T any](left, right []T) [][]T {
	res := make([][]T, 0)

	for _, r := range right {
		re := make([]T, 0)
		re = append(re, left...)
		re = append(re, r)
		res = append(res, re)
	}

	return res
}

func CombinationIndexes(n, k int) iter.Seq[[]int] {
	return func(yield func([]int) bool) {
		for ki := range k + 1 {
			val := make([]int, ki)

			if !fillCombinations(val, n, 0, yield) {
				return
			}
		}
	}
}

func fillCombinations(indexes []int, n, i int, yield func([]int) bool) bool {
	if i == len(indexes) {
		return yield(indexes)
	}

	for ni := range n {
		indexes[i] = ni
		proceed := fillCombinations(indexes, n, i+1, yield)

		if !proceed {
			return false
		}
	}

	return true
}

func Pairs[T any](values []T) [][]T {
	pairs := make([][]T, 0)

	for i, l := range values {
		for _, r := range values[i+1:] {
			pairs = append(pairs, []T{l, r})
		}
	}

	return pairs
}

func ReverseAscii(in string) string {
	r := []rune(in)
	slices.Reverse(r)
	return string(r)
}

func Make2d[T any](width, height int, init T) [][]T {
	grid := make([][]T, height)

	for y := 0; y < height; y += 1 {
		grid[y] = make([]T, width)

		for x := 0; x < width; x += 1 {
			grid[y][x] = init
		}
	}

	return grid
}

func Make1d[T any](size int, init T) []T {
	vec := make([]T, size)

	for y := 0; y < size; y += 1 {
		vec[y] = init
	}

	return vec
}

func Last[T any](s []T) T {
	return s[len(s)-1]
}

func ConcatIters[T any](seqs ...iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, seq := range seqs {
			for v := range seq {
				if !yield(v) {
					return
				}
			}
		}
	}
}

func MapContains[K comparable, V any](m map[K]V, k K) bool {
	_, ok := m[k]

	return ok
}

func DigitsCount[T constraints.Integer](val T) int {
	if val == 0 {
		return 1
	}

	return int(math.Floor(math.Log10(math.Abs(float64(val))))) + 1
}

func Assert(cond bool, createMessage func() string) {
	if !cond {
		panic(createMessage())
	}
}
