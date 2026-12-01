package main

import (
	"log"
	"math"
	"os"
	"strconv"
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
	m := make(map[string]int)

	s := strings.SplitSeq(in, "\n")

	for e := range s {
		m[e] += 1
	}

	ids := [3]int{}
	for i := range 3 {
		key := ""
		val := 0
		for k, v := range m {
			if v > val {
				val = v
				key = k
			}
		}
		ids[i], _ = strconv.Atoi(key)
		delete(m, key)
	}

	return ids[0] * ids[1] * ids[2]
}

func SolveTwo(in string) any {
	m := make(map[string]int)

	s := strings.SplitSeq(in, "\n")

	for e := range s {
		m[e] += 1
	}

	ids := [3]int{}
	for i := range 3 {
		key := ""
		val := math.MaxInt
		for k, v := range m {
			if v < val {
				val = v
				key = k
			}
		}
		ids[i], _ = strconv.Atoi(key)
		delete(m, key)
	}

	return ids[0] * ids[1] * ids[2]
}
