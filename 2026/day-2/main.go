package main

import (
	"fmt"
	"os"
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
	return calculateDistance(input)
}

func part2(input string) int {
	tempMap := make(map[string]int)
	for _, letter := range strings.Split(input, "") {
		_, ok := tempMap[letter]
		if !ok {
			tempMap[letter] = 1
			continue
		}
		tempMap[letter]++
	}

	newInput := ""
	for _, r := range "rvbgyo" {
		for range tempMap[string(r)] {
			newInput = newInput + string(r)
		}
	}
	return calculateDistance(newInput)
}

func calculateDistance(input string) int {
	travelDistance := 0
	currentPosition := "r"
	for _, letter := range strings.Split(input, "") {
		currentCombo := currentPosition + letter
		switch currentCombo {
		case "ro":
			travelDistance = travelDistance + 1
		case "ry":
			travelDistance = travelDistance + 2
		case "rg":
			travelDistance = travelDistance + 3
		case "rb":
			travelDistance = travelDistance + 4
		case "rv":
			travelDistance = travelDistance + 5

		case "oy":
			travelDistance = travelDistance + 1
		case "og":
			travelDistance = travelDistance + 2
		case "ob":
			travelDistance = travelDistance + 3
		case "ov":
			travelDistance = travelDistance + 4
		case "or":
			travelDistance = travelDistance + 5

		case "yg":
			travelDistance = travelDistance + 1
		case "yb":
			travelDistance = travelDistance + 2
		case "yv":
			travelDistance = travelDistance + 3
		case "yr":
			travelDistance = travelDistance + 4
		case "yo":
			travelDistance = travelDistance + 5

		case "gb":
			travelDistance = travelDistance + 1
		case "gv":
			travelDistance = travelDistance + 2
		case "gr":
			travelDistance = travelDistance + 3
		case "go":
			travelDistance = travelDistance + 4
		case "gy":
			travelDistance = travelDistance + 5

		case "bv":
			travelDistance = travelDistance + 1
		case "br":
			travelDistance = travelDistance + 2
		case "bo":
			travelDistance = travelDistance + 3
		case "by":
			travelDistance = travelDistance + 4
		case "bg":
			travelDistance = travelDistance + 5

		case "vr":
			travelDistance = travelDistance + 1
		case "vo":
			travelDistance = travelDistance + 2
		case "vy":
			travelDistance = travelDistance + 3
		case "vg":
			travelDistance = travelDistance + 4
		case "vb":
			travelDistance = travelDistance + 5

		default:
			travelDistance = travelDistance + 6
		}
		currentPosition = letter
	}
	return travelDistance
}
