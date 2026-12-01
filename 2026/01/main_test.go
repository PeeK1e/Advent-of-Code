package main_test

import (
	main "26/01"
	"testing"

	"gotest.tools/assert"
)

const example string = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestOne(t *testing.T) {
	out := main.SolveOne(example)

	assert.Equal(t, 186276, out)
}

func TestTwo(t *testing.T) {
	out := main.SolveTwo(example)

	assert.Equal(t, 193050, out)
}
