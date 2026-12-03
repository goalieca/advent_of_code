package main

import (
	"fmt"
	"os"
	"sort"
)

func elves(filename string, sorted bool) int {
	dat, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	// strip newline
	if len(dat) > 0 {
		dat = dat[:len(dat)-1]
	}

	mapping := map[uint8]int{
		'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5,
	}

	if sorted {
		// basicaly reversed and rotated 1
		order := map[uint8]int{
			'r': 0, 'v': 1, 'b': 2, 'g': 3, 'y': 4, 'o': 5,
		}
		sort.Slice(dat, func(i, j int) bool {
			return order[dat[i]] < order[dat[j]]
		})
	}

	pos := 0
	dist := 0
	for _, c := range dat {
		way := mapping[c]
		if way == pos {
			dist += 6
		} else if way > pos {
			dist += way - pos
		} else {
			dist += way + 6 - pos
		}
		pos = way
		// fmt.Printf("c = %c, way = %d, dist = %d, pos = %d\n", c, way, dist, pos)
	}

	// sort the map
	return dist
}

func main() {
	tests := []int{11, 30, 35, 33, 55, 103}
	for i, ans := range tests {
		filename := fmt.Sprintf("test%d.input", i+1)
		out := elves(filename, i > 2)
		fmt.Printf("test: expected %d got %d\n", ans, out)
	}

	out1 := elves("dec2.input", false)
	fmt.Printf("out1 %d\n", out1)

	out2 := elves("dec2.input", true)
	fmt.Printf("out2 %d\n", out2)
}
