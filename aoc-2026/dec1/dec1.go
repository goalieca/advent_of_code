package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func elves(filename string, ascending bool) int {
	// open file
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// read file line by line into map
	nums := make(map[int]int)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}

		nums[num]++
	}

	//sort unordered map by sorting a copy of the keys
	keys := make([]int, len(nums))
	i := 0
	for key := range nums {
		keys[i] = key
		i++
	}

	sort.Slice(keys, func(i, j int) bool {
		if ascending {
			return nums[keys[i]] < nums[keys[j]]
		}
		return nums[keys[i]] > nums[keys[j]]
	})

	product := 1
	for _, key := range keys[:3] {
		product *= key
	}

	// sort the map
	return product
}

func main() {
	// test
	test1 := elves("test.input", false)
	if test1 != 186276 {
		fmt.Printf("test1 failed with = %d\n", test1)
	}

	test2 := elves("test.input", true)
	if test2 != 193050 {
		fmt.Printf("test2 failed with = %d\n", test2)
	}

	out1 := elves("dec1.input", false)
	fmt.Printf("out1 %d\n", out1)

	out2 := elves("dec1.input", true)
	fmt.Printf("out2 %d\n", out2)

}
