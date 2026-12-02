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
	const pattern string = "roygbv"
	dist := 0

	for _, b := range in {
		offset := dist % 6 // gives current position in the pattern
		idx := 0
		// check if current letter is the same as the one we are looking for
		if rune(pattern[offset]) == b {
			idx++
		}
		for b != rune(pattern[(offset+idx)%6]) {
			idx++
		}
		dist += idx
	}

	return dist
}

func SolveTwo(in string) any {
	// get the points order
	var defaultPattern string = "oygbvr"

	m := make(map[rune]int)

	for _, e := range in {
		m[rune(e)] += 1
	}

	var prog strings.Builder
	for i := range 6 {
		idx := len(defaultPattern) - 1 - i
		letter := defaultPattern[idx]

		n := m[rune(letter)]
		for range n {
			prog.WriteString(string(letter))
		}
	}

	return SolveOne(prog.String())
}
