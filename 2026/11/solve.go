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

func main() {
	timeStart := time.Now()
	inputFile, err := os.Open("input")
	checkError(err)

	part1 := 2026
	scanner := bufio.NewScanner(inputFile)
	for scanner.Scan() {
		line := scanner.Text()

		var firstNumber, secondNumber int
		var comparison string
		conditionFound := strings.Contains(line, "if")
		accOnLeft := strings.Contains(line, "acc = acc +")

		var leftSide, rightSide string
		if conditionFound {
			leftSide = line[:strings.LastIndex(line, "if")-1]
			rightSide = line[strings.LastIndex(line, "if")+3:]
			fmt.Sscanf(rightSide, "acc %s %d", &comparison, &secondNumber)
		} else {
			leftSide = line
		}

		var tmpNum int
		if accOnLeft {
			fmt.Sscanf(leftSide, "acc = acc + %d", &firstNumber)
			tmpNum = part1 + firstNumber
		} else {
			fmt.Sscanf(leftSide, "acc = %d - acc", &firstNumber)
			tmpNum = firstNumber - part1
		}

		if conditionFound {
			if comparison == "<" && part1 < secondNumber {
				part1 = tmpNum
			} else if comparison == ">" && part1 > secondNumber {
				part1 = tmpNum
			}
		} else {
			part1 = tmpNum
		}
	}

	fmt.Printf("Part1: %d\n", part1)
	fmt.Printf("Total time elapsed: %dms\n", time.Since(timeStart).Milliseconds())
}
