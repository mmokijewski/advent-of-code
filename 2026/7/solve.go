package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}

type fromType struct {
	relative string
	x, y     int
}

func main() {
	start := time.Now()
	inputFile, err := os.Open("input")
	checkError(err)

	readyMap := make(map[string][2]int)
	fromMap := make(map[string]fromType)
	betweenMap := make(map[string][2]string)

	scanner := bufio.NewScanner(inputFile)
	numberOfLines := 0
	for scanner.Scan() {
		numberOfLines++
		line := scanner.Text()
		if strings.Contains(line, "at") {
			// A is at 10606,13707
			var name string
			var x, y int
			fmt.Sscanf(line, "%s is at %d,%d", &name, &x, &y)
			readyMap[name] = [2]int{x, y}
		} else if strings.Contains(line, "from") {
			// C is -91,+60 from D
			var name, relative string
			var x, y int
			fmt.Sscanf(line, "%s is %d,%d from %s", &name, &x, &y, &relative)
			fromMap[name] = fromType{relative, x, y}
		} else if strings.Contains(line, "between") {
			// D is between E and B
			var name, relative1, relative2 string
			fmt.Sscanf(line, "%s is between %s and %s", &name, &relative1, &relative2)
			betweenMap[name] = [2]string{relative1, relative2}
		}
	}

	_, shovelExists := readyMap["SHOVEL"]
	for !shovelExists {
		for k, v := range fromMap {
			_, exists := readyMap[k]
			_, relativeExists := readyMap[v.relative]
			if !exists && relativeExists {
				readyMap[k] = [2]int{readyMap[v.relative][0] + v.x, readyMap[v.relative][1] + v.y}
			}
		}
		for k, v := range betweenMap {
			_, exists := readyMap[k]
			_, relative1Exists := readyMap[v[0]]
			_, relative2Exists := readyMap[v[1]]
			if !exists && relative1Exists && relative2Exists {
				readyMap[k] = [2]int{(readyMap[v[0]][0] + readyMap[v[1]][0]) / 2, (readyMap[v[0]][1] + readyMap[v[1]][1]) / 2}
			}
		}
		_, shovelExists = readyMap["SHOVEL"]
	}

	fmt.Printf("Part1: %d,%d\n", readyMap["SHOVEL"][0], readyMap["SHOVEL"][1])
	fmt.Printf("Total time elapsed: %dms\n", time.Since(start).Milliseconds())
}
