package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"golang.org/x/exp/slices"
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
	stepOne := []string{}
	id := 0
	for i, char := range input {
		value, _ := strconv.Atoi(string(char))
		if i%2 != 0 {
			for j := 0; j < value; j++ {
				stepOne = append(stepOne, ".")
			}
		} else {
			for j := 0; j < value; j++ {
				stepOne = append(stepOne, strconv.Itoa(id))
			}
			id++
		}
	}

	for i, line := range stepOne {
		if line == "." {
			for j := len(stepOne) - 1; j > i; j-- {
				if stepOne[j] != "." {
					stepOne[i], stepOne[j] = stepOne[j], stepOne[i]
					break
				}
			}
		}
	}
	count := 0
	for i, char := range stepOne {
		if char == "." {
			continue
		}
		value, _ := strconv.Atoi(string(char))
		count += value * i
	}

	return count
}

type file struct {
	id   int
	size int
	free bool
}

func part2(input string) int {
	files := []file{}
	id := 0
	for i, char := range input {
		value, _ := strconv.Atoi(string(char))
		if i%2 != 0 {
			files = append(files, file{size: value, free: true})
		} else {
			files = append(files, file{id: id, size: value})
			id++
		}
	}

	for i := len(files) - 1; i >= 0; i-- {
		if files[i].free {
			continue
		}
		for j, freeSpace := range files {
			if freeSpace.free && freeSpace.size >= files[i].size && i > j {
				moveFile(files, i, j)
				break
			}
		}
	}

	count := 0
	counter := 0
	for y := 0; ; y++ {
		for t := 0; t < files[y].size; t++ {
			if files[y].free {
				counter++
				continue
			}
			count += files[y].id * counter
			counter++
		}
		if y == len(files)-1 {
			break
		}
	}

	return count
}

func moveFile(files []file, indexToRemove, indexWhereToInsert int) {
	file := files[indexToRemove]
	files = append(files[:indexToRemove], files[indexToRemove+1:]...)

	files = slices.Insert(files, indexWhereToInsert, file)

	files[indexWhereToInsert+1].size -= file.size
	files[indexToRemove].size += file.size
}
