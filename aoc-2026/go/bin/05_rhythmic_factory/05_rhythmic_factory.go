package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/mtratsiuk/adventofcode/gotils"
	"go.spris.dev/x"
)

func main() {
	in := gotils.ReadInput("05_rhythmic_factory")

	fmt.Println(solve1(in))
	fmt.Println(solve2(in))
}

func solve1(in string) int {
	sum := 0
	seen := gotils.NewSet[int]()
	actions := ParseActions(in)

	for idxs := range gotils.CombinationIndexes(len(actions), 3) {
		value := 0

		for _, idx := range idxs {
			value = actions[idx].Run(value)
		}

		if seen.Has(value) {
			continue
		}

		sum += value
		seen.Add(value)
	}

	return sum
}

func solve2(in string) int {
	sum := 0
	seen := gotils.NewSet[int]()
	actions := ParseActions(in)
	starts := gotils.NewQueue[int]()
	starts.Push(0)

	for !starts.Empty() {
		start := starts.Pop()

		for idxs := range gotils.CombinationIndexes(len(actions), 3) {
			value := start

			for _, idx := range idxs {
				newValue := actions[idx].Run(value)

				if newValue/10_000 == 0 {
					value = newValue
				}
			}

			if seen.Has(value) {
				continue
			}

			sum += value
			seen.Add(value)
			starts.Push(value)
		}
	}

	return sum
}

func ParseActions(in string) []Action {
	return x.IterSeq(strings.SplitSeq(in, " ")).
		Map(ParseAction).
		Collect()
}

type Action interface {
	Run(value int) int
	String() string
}

func ParseAction(action string) Action {
	if strings.Contains(action, "[oct]") {
		return ActionOct{}
	}

	if strings.Contains(action, "[bksp]") {
		return ActionBksp{}
	}

	if before, after, ok := strings.Cut(action, "->"); ok {
		return ActionReplace{before[1:], after[:len(after)-1]}
	}

	if rest, ok := strings.CutPrefix(action, "[*"); ok {
		return ActionMult{x.MustInt(strings.TrimSuffix(rest, "]"))}
	}

	if rest, ok := strings.CutPrefix(action, "[/"); ok {
		return ActionDiv{x.MustInt(strings.TrimSuffix(rest, "]"))}
	}

	return ActionAppend{x.MustInt(strings.Trim(action, "[]"))}
}

type ActionAppend struct {
	value int
}

func (a ActionAppend) Run(value int) int {
	return value*10 + a.value
}

func (a ActionAppend) String() string {
	return fmt.Sprintf("[%v]", a.value)
}

type ActionMult struct {
	value int
}

func (a ActionMult) Run(value int) int {
	return value * a.value
}

func (a ActionMult) String() string {
	return fmt.Sprintf("[*%v]", a.value)
}

type ActionDiv struct {
	value int
}

func (a ActionDiv) Run(value int) int {
	return value / a.value
}

func (a ActionDiv) String() string {
	return fmt.Sprintf("[/%v]", a.value)
}

type ActionReplace struct {
	from, to string
}

func (a ActionReplace) Run(value int) int {
	valueStr := strconv.FormatInt(int64(value), 10)
	return x.MustInt(strings.ReplaceAll(valueStr, a.from, a.to))
}

func (a ActionReplace) String() string {
	return fmt.Sprintf("[%v->%v]", a.from, a.to)
}

type ActionOct struct{}

func (a ActionOct) Run(value int) int {
	return x.MustInt(strconv.FormatInt(int64(value), 8))
}

func (a ActionOct) String() string {
	return "[oct]"
}

type ActionBksp struct{}

func (a ActionBksp) Run(value int) int {
	return value / 10
}

func (a ActionBksp) String() string {
	return "[bksp]"
}
