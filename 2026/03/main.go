package main

import (
	"log"
	"os"
	"strings"
)

func main() {
	in, err := os.ReadFile("./input")
	if err != nil {
		log.Fatal("err on read", err)
	}

	log.Print(SolveOne(string(in)))
	log.Print(SolveTwo(string(in)))
}

func SolveOne(in string) any {
	f := Init(in)

	count := 0
	for y := range f.F {
		for x := range f.F[y] {
			dists := f.GetDistances(x, y)

			for _, d := range dists {
				if f.CheckSquare(x, y, d) {
					count++
				}
			}
		}
	}

	return count
}

func SolveTwo(in string) any {
	f := Init(in)

	count := 0
	for y := range f.F {
		for x := range f.F[y] {
			if f.F[y][x] == '#' {
				vec := f.FindVecsForPoint(x, y)

				for _, v := range vec {
					if f.CheckSquareFromVec(x, y, v) {
						count++
					}
				}
			}
		}
	}

	return count
}

type Field struct {
	F [][]rune
}

type Point struct {
	X int
	Y int
}

type Vector struct {
	X int
	Y int
}

func Init(in string) Field {
	lines := strings.Split(in, "\n")

	if len(lines) < 2 {
		return Field{}
	}

	l := len(lines)
	if lines[len(lines)-1] == "" {
		l = len(lines) - 1
	}

	f := Field{
		F: make([][]rune, l),
	}

	for y, line := range strings.Split(in, "\n") {
		if len(line) == 0 {
			continue
		}
		l := make([]rune, len(line))
		for x, r := range line {
			l[x] = r
		}
		f.F[y] = l
	}

	return f
}

func (f Field) GetDistances(x, y int) []int {
	if y >= len(f.F) {
		return nil
	}

	line := f.F[y]
	dists := make([]int, 0, len(line))
	i := x + 1
	for i < len(line) {
		if line[i] == '#' {
			dists = append(dists, (i - x))
		}
		i++
	}

	return dists
}

func (f Field) CheckSquare(x, y, d int) bool {
	// bounds check
	if y+d >= len(f.F) {
		return false
	}
	if x+d >= len(f.F[y]) {
		return false
	}

	// upper right
	if f.F[y][x+d] != '#' {
		return false
	}
	// bottom right
	if f.F[y+d][x+d] != '#' {
		return false
	}
	if f.F[y][x] != '#' {
		return false
	}
	// bottom left
	if f.F[y+d][x] != '#' {
		return false
	}

	return true
}

// finds all vectors from a point
func (f Field) FindVecsForPoint(x, y int) []Vector {
	v := make([]Vector, 0)
	for dy := y; dy < len(f.F); dy++ {
		for dx := x + 1; dx < len(f.F[dy]); dx++ {
			if f.F[dy][dx] == '#' {
				v = append(v, Vector{
					X: dx - x,
					Y: dy - y,
				})
			}
		}
	}
	return v
}

func (f Field) CheckSquareFromVec(x, y int, vec Vector) bool {
	if len(f.F) < 1 {
		return false
	}

	heigth := len(f.F)
	width := len(f.F[0])

	points := make([]Point, 4)

	points[0] = Point{
		X: x,
		Y: y,
	}
	points[1] = Point{
		X: x + vec.X,
		Y: y + vec.Y,
	}
	points[2] = Point{
		X: x + vec.X + (-1 * vec.Y),
		Y: y + vec.Y + vec.X,
	}
	points[3] = Point{
		X: x + (-1 * vec.Y),
		Y: y + vec.X,
	}

	for _, p := range points {
		// check bounds
		if p.X < 0 || width <= p.X || p.Y < 0 || heigth <= p.Y {
			return false
		}
		if f.F[p.Y][p.X] != '#' {
			return false
		}
	}

	return true
}
