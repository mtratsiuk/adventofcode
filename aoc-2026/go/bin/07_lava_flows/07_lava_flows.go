package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/mtratsiuk/adventofcode/gotils"
)

func main() {
	in := gotils.ReadInput("07_lava_flows")

	fmt.Println(solve1(in))
	fmt.Println(solve2(in))
}

func solve1(in string) string {
	doc := ParseInstructions(in)
	walker := InstructionsDocumentWalker{doc}
	coords := doc["SHOVEL"].Accept(&walker)

	return fmt.Sprintf("%v,%v", coords.X, coords.Y)
}

func solve2(in string) string {
	return ""
}

var reInstrAt = regexp.MustCompile(`(\S+) is at (\d+),(\d+)`)
var reInstrOffset = regexp.MustCompile(`(\S+) is ([+-]?\d+),([+-]?\d+) from (\S+)`)
var reInstrBetween = regexp.MustCompile(`(\S+) is between (\S+) and (\S+)`)

func ParseInstructions(in string) InstructionsDocument {
	doc := make(InstructionsDocument, 0)

	for line := range strings.SplitSeq(in, "\n") {
		if matches := reInstrAt.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			x := gotils.MustParseInt(matches[2])
			y := gotils.MustParseInt(matches[3])

			doc[name] = InstrAt{
				Name: name,
				Pos:  gotils.NewPos2d(x, y),
			}

			continue
		}

		if matches := reInstrOffset.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			x := gotils.MustParseInt(matches[2])
			y := gotils.MustParseInt(matches[3])
			from := matches[4]

			doc[name] = InstrOffset{
				Name:   name,
				From:   from,
				Offset: gotils.NewPos2d(x, y),
			}

			continue
		}

		if matches := reInstrBetween.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			left := matches[2]
			right := matches[3]

			doc[name] = InstrBetween{
				Name:  name,
				Left:  left,
				Right: right,
			}

			continue
		}
	}

	return doc
}

type InstructionsDocument map[string]Instruction

type InstructionsDocumentWalker struct {
	doc InstructionsDocument
}

func (walker *InstructionsDocumentWalker) VisitAt(instr InstrAt) gotils.Pos2d {
	return instr.Pos
}

func (walker *InstructionsDocumentWalker) VisitOffset(instr InstrOffset) gotils.Pos2d {
	return walker.doc[instr.From].Accept(walker).Move(instr.Offset)
}

func (walker *InstructionsDocumentWalker) VisitBetween(instr InstrBetween) gotils.Pos2d {
	return walker.doc[instr.Left].Accept(walker).Move(walker.doc[instr.Right].Accept(walker)).Div(2)
}

type InstructionVisitor interface {
	VisitAt(instr InstrAt) gotils.Pos2d
	VisitOffset(instr InstrOffset) gotils.Pos2d
	VisitBetween(instr InstrBetween) gotils.Pos2d
}

type Instruction interface {
	Accept(visitor InstructionVisitor) gotils.Pos2d
}

type InstrAt struct {
	Name string
	Pos  gotils.Pos2d
}

func (instr InstrAt) Accept(visitor InstructionVisitor) gotils.Pos2d {
	return visitor.VisitAt(instr)
}

type InstrOffset struct {
	Name   string
	From   string
	Offset gotils.Pos2d
}

func (instr InstrOffset) Accept(visitor InstructionVisitor) gotils.Pos2d {
	return visitor.VisitOffset(instr)
}

type InstrBetween struct {
	Name  string
	Left  string
	Right string
}

func (instr InstrBetween) Accept(visitor InstructionVisitor) gotils.Pos2d {
	return visitor.VisitBetween(instr)
}
