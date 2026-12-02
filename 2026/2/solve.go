package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	start := time.Now()
	inputFile, err := os.Open("input")
	checkError(err)

	sequence := "roygbv"

	distanceMap := make(map[string]int)

	for k, v := range sequence {
		distanceMap[fmt.Sprintf("%c%c", v, v)] = len(sequence)
		for x, y := range sequence[k+1:] {
			distanceMap[fmt.Sprintf("%c%c", v, y)] = x + 1
			distanceMap[fmt.Sprintf("%c%c", y, v)] = len(sequence) - x - 1
		}
	}

	var input string
	scanner := bufio.NewScanner(inputFile)
	for scanner.Scan() {
		input = scanner.Text()
	}
	// Robot always starts from red
	input = fmt.Sprintf("%s%s", "r", input)

	part1 := 0
	letterCount := make(map[rune]int)
	for k, v := range input {
		letterCount[v] += 1
		if k < len(input)-1 {
			part1 += distanceMap[input[k:k+2]]
		}
	}

	part2 := 0
	lastLetter := 'r'
	for _, letter := range "rvbgyo" {
		if letterCount[letter] > 1 {
			part2 += (letterCount[letter] - 1) * 6
		}
		if letterCount[letter] > 0 && letter != 'r' {
			part2 += distanceMap[fmt.Sprintf("%c%c", lastLetter, letter)]
			lastLetter = letter
		}
	}

	fmt.Printf("Part1: %d\n", part1)
	fmt.Printf("Part2: %d\n", part2)
	fmt.Printf("Total time elapsed: %dms\n", time.Since(start).Milliseconds())
}
