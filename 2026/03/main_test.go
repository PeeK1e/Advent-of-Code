package main_test

import (
	main "26/03"
	"fmt"
	"testing"

	"gotest.tools/assert"
)

const example string = `#.###
.##.#
##.##
.#.#.
.##.#
`

func TestOne(t *testing.T) {
	out := main.SolveOne(`#.#.#
.....
#.#.#
.....
#.#.#`)
	assert.Equal(t, 5, out)

	out = main.SolveOne(`.....
.....
.##..
.##..
.....
`)
	assert.Equal(t, 1, out)

	out = main.SolveOne(`#####
#####
#####
#####
#####`)
	assert.Equal(t, 30, out)
}

func TestTwo(t *testing.T) {
	out := main.SolveTwo(example)

	assert.Equal(t, 193050, out)
}

func TestInit(t *testing.T) {
	f := main.Init(example)

	assert.Equal(t, 5, len(f.F))

	for _, l := range f.F {
		for _, r := range l {
			fmt.Print(string(r))
		}
		fmt.Println()
	}
}

func TestDists(t *testing.T) {
	f := main.Init(example)

	d := f.GetDistances(0, 0)

	assert.Equal(t, 3, len(d))
	assert.Equal(t, 2, d[0])
	assert.Equal(t, 3, d[1])
	assert.Equal(t, 4, d[2])
}

func TestSquare(t *testing.T) {
	f := main.Init(example)

	d := f.CheckSquare(1, 1, 3)

	assert.Equal(t, true, d)
}

func TestFindVec(t *testing.T) {
	f := main.Init(`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`)

	v := f.FindVecsForPoint(2, 0)
	assert.Equal(t, 5, len(v))
}

func TestFindSquareFromVec(t *testing.T) {
	f := main.Init(`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`)

	v := f.FindVecsForPoint(2, 0)
	assert.Equal(t, 5, len(v))

	ok := f.CheckSquareFromVec(2, 0, v[0])
	assert.Equal(t, true, ok)
}

func TestSolveTwo(t *testing.T) {
	out := main.SolveTwo(`..#..
.....
#...#
.....
..#..`)
	assert.Equal(t, 1, out)

	out = main.SolveTwo(`#...#
.....
.....
.....
#...#`)
	assert.Equal(t, 1, out)

	out = main.SolveTwo(`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`)
	assert.Equal(t, 6, out)

	out = main.SolveTwo(`#######
#######
#######
#######
#######
#######
#######`)
	assert.Equal(t, 196, out)
}
