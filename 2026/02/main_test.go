package main_test

import (
	main "26/02"
	"testing"

	"gotest.tools/assert"
)

func TestOne(t *testing.T) {
	out := main.SolveOne("obbvb")
	assert.Equal(t, 16, out)

	out = main.SolveOne("roygbv")
	assert.Equal(t, 11, out)

	out = main.SolveOne("vbgyor")
	assert.Equal(t, 30, out)

	out = main.SolveOne("vvvvvv")
	assert.Equal(t, 35, out)
}

func TestTwo(t *testing.T) {
	out := main.SolveTwo("rybryb")
	assert.Equal(t, 32, out)

	out = main.SolveTwo("vrvbvg")
	assert.Equal(t, 33, out)

	out = main.SolveTwo("groovyyoyo")
	assert.Equal(t, 55, out)

	out = main.SolveTwo("roygbvroygbvroygbv")
	assert.Equal(t, 103, out)
}
