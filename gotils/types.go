package gotils

import (
	"iter"
	"maps"
	"slices"

	"golang.org/x/exp/constraints"
)

type Numeric interface {
	constraints.Integer | constraints.Float
}

type Set[T comparable] struct {
	data map[T]struct{}
}

func NewSet[T comparable]() Set[T] {
	s := Set[T]{make(map[T]struct{}, 0)}
	return s
}

func (s *Set[T]) Add(v T) {
	s.data[v] = struct{}{}
}

func (s *Set[T]) Remove(v T) {
	delete(s.data, v)
}

func (s *Set[T]) Has(v T) bool {
	_, ok := s.data[v]
	return ok
}

func (s *Set[T]) Items() iter.Seq[T] {
	return maps.Keys(s.data)
}

func (s *Set[T]) Size() int {
	return len(s.data)
}

type Queue[T any] struct {
	data []T
}

func NewQueue[T any]() Queue[T] {
	q := Queue[T]{}
	q.data = make([]T, 0)
	return q
}

func (q *Queue[T]) Push(v T) {
	q.data = append(q.data, v)
}

func (q *Queue[T]) PopLeft() T {
	if len(q.data) == 0 {
		panic("PopLeft: queue is empty")
	}

	v := q.data[0]

	if len(q.data) > 1 {
		q.data = q.data[1:]
	} else {
		q.data = q.data[:0]
	}

	return v
}

func (q *Queue[T]) Pop() T {
	if len(q.data) == 0 {
		panic("Pop: queue is empty")
	}

	v := q.data[len(q.data)-1]
	q.data = q.data[0 : len(q.data)-1]

	return v
}

func (q *Queue[T]) Empty() bool {
	return len(q.data) == 0
}

func (q *Queue[T]) Items() []T {
	return q.data
}

type Pos2d struct {
	X int
	Y int
}

func NewPos2d(x, y int) Pos2d {
	return Pos2d{x, y}
}

func (p Pos2d) Move(d Pos2d) Pos2d {
	return Pos2d{p.X + d.X, p.Y + d.Y}
}

func (p Pos2d) Add(d Pos2d) Pos2d {
	return Pos2d{p.X + d.X, p.Y + d.Y}
}

func (p Pos2d) Sub(d Pos2d) Pos2d {
	return Pos2d{p.X - d.X, p.Y - d.Y}
}

func (p Pos2d) Scale(val int) Pos2d {
	return Pos2d{p.X * val, p.Y * val}
}

func (p Pos2d) Div(val int) Pos2d {
	return Pos2d{p.X / val, p.Y / val}
}

func (p Pos2d) NextDirection90Clockwise() Pos2d {
	return Directions90[(slices.Index(Directions90, p)+1)%len(Directions90)]
}

func (p Pos2d) IsOutOfBounds(width, height int) bool {
	return p.X < 0 || p.X >= width || p.Y < 0 || p.Y >= height
}

var (
	DirN  = Pos2d{0, -1}
	DirNE = Pos2d{1, -1}
	DirE  = Pos2d{1, 0}
	DirSE = Pos2d{1, 1}
	DirS  = Pos2d{0, 1}
	DirSW = Pos2d{-1, 1}
	DirW  = Pos2d{-1, 0}
	DirNW = Pos2d{-1, -1}
)

var Directions90 = []Pos2d{
	DirW,
	DirN,
	DirE,
	DirS,
}

var DirectionsAll = []Pos2d{
	DirN,
	DirNE,
	DirE,
	DirSE,
	DirS,
	DirSW,
	DirW,
	DirNW,
}

type Vec2 struct {
	From, To Pos2d
}

func NewVec2(from, to Pos2d) Vec2 {
	return Vec2{from, to}
}

func (v Vec2) Reverse() Vec2 {
	return Vec2{v.To, v.From}
}

func (v Vec2) Sides() (int, int) {
	return v.To.X - v.From.X, v.To.Y - v.From.Y
}

func (v Vec2) NormaliseInt() Vec2 {
	dx, dy := v.Sides()
	gcd := Gcd(Abs(dx), Abs(dy))

	return Vec2{v.From, NewPos2d(v.From.X+dx/gcd, v.From.Y+dy/gcd)}
}

func (v Vec2) Scale(value int) Vec2 {
	dx, dy := v.Sides()

	return Vec2{v.From, NewPos2d(v.From.X+dx*value, v.From.Y+dy*value)}
}

func (v Vec2) Add(dx, dy int) Vec2 {
	return NewVec2(v.From, NewPos2d(v.To.X+dx, v.To.Y+dy))
}
