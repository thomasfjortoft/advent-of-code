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
	puzzleInput := parseInput(input)

	for i := 0; i < len(puzzleInput.moves); i++ {
		move := puzzleInput.moves[i]

		NextPos := pos{
			x: puzzleInput.position.x + move.x,
			y: puzzleInput.position.y + move.y,
		}
		shouldMove := true
		if puzzleInput.mapInput[NextPos.y][NextPos.x] == "#" {
			continue
		} else if puzzleInput.mapInput[NextPos.y][NextPos.x] == "O" {
			NextNextPos := pos{
				x: NextPos.x + move.x,
				y: NextPos.y + move.y,
			}
			if puzzleInput.mapInput[NextNextPos.y][NextNextPos.x] == "." {
				puzzleInput.mapInput[NextPos.y][NextPos.x] = "."
				puzzleInput.mapInput[NextNextPos.y][NextNextPos.x] = "O"
			} else if puzzleInput.mapInput[NextNextPos.y][NextNextPos.x] == "O" {
				for {
					NextNextPos = pos{
						x: NextNextPos.x + move.x,
						y: NextNextPos.y + move.y,
					}
					if puzzleInput.mapInput[NextNextPos.y][NextNextPos.x] == "." {
						puzzleInput.mapInput[NextPos.y][NextPos.x] = "."
						puzzleInput.mapInput[NextNextPos.y][NextNextPos.x] = "O"
						break
					} else if puzzleInput.mapInput[NextNextPos.y][NextNextPos.x] == "#" {
						shouldMove = false
						break
					}
				}
			} else if puzzleInput.mapInput[NextNextPos.y][NextNextPos.x] == "#" {
				shouldMove = false
			}
		}

		if shouldMove {
			puzzleInput.mapInput[puzzleInput.position.y][puzzleInput.position.x] = "."
			puzzleInput.mapInput[NextPos.y][NextPos.x] = "@"
			puzzleInput.position = NextPos
		}
	}
	puzzleInput.printMap()

	count := 0
	for row, v := range puzzleInput.mapInput {
		for col, va := range v {
			if va == "O" {
				count += (100*row) + col
			}
		}
	}

	return count
}

func part2(input string) int {
	return 0
}

func parseInput(input string) puzzle {
	startPos := pos{}
	var mapInput [][]string
	split := strings.Split(input, "\n\n")
	for i, s := range strings.Split(split[0], "\n") {
		row := strings.Split(s, "")
		atIndex := strings.LastIndex(s, "@")
		if atIndex != -1 {
			startPos.x = atIndex
			startPos.y = i
		}
		mapInput = append(mapInput, row)
	}
	moves := []pos{}
	for _, v := range strings.Split(split[1], "\n") {
		for _, va := range strings.Split(v, "") {
			pos := pos{}
			if va == "<" {
				pos.x, pos.y = -1, 0
			} else if va == "^" {
				pos.x, pos.y = 0, -1
			} else if va == ">" {
				pos.x, pos.y = 1, 0
			} else if va == "v" {
				pos.x, pos.y = 0, 1
			}
			moves = append(moves, pos)

		}
	}

	return puzzle{
		position: startPos,
		mapInput: mapInput,
		moves:    moves,
	}
}

type puzzle struct {
	position pos
	mapInput [][]string
	moves    []pos
}

type pos struct {
	x, y int
}

func (p puzzle) printMap() {
	for _, v := range p.mapInput {
		fmt.Printf("%v\n", strings.Join(v, ""))
	}
	println()
}
