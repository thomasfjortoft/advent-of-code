package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

func main() {
	input, err := os.ReadFile("./input")

	if err != nil {
		panic(err)
	}

	start := time.Now()
	fmt.Printf("Part1: %d took %s \n", part1(string(input)), time.Since(start))

	start = time.Now()
	fmt.Printf("Part2: %d took %s \n", part2(string(input)), time.Since(start))
}

func part1(input string) int {
	sortedList := convertAndSortAscList(input)
	return sortedList[0] * sortedList[1] * sortedList[2]
}

func part2(input string) int {
	sortedList := convertAndSortAscList(input)
	lengthOfList := len(sortedList)
	return sortedList[lengthOfList-1] * sortedList[lengthOfList-2] * sortedList[lengthOfList-3]
}

func convertAndSortAscList(input string) []int {
	commonListCount := make(map[int]int)
	for _, key := range strings.Split(input, "\n") {
		number, _ := strconv.Atoi(key)
		_, ok := commonListCount[number]
		if !ok {
			commonListCount[number] = 1
			continue
		}
		commonListCount[number]++
	}

	keys := slices.SortedFunc(maps.Keys(commonListCount), func(a, b int) int {
		return cmp.Compare(commonListCount[b], commonListCount[a])
	})

	return keys
}
