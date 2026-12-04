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

func cutBarcodeIntoParts(line string, length int) []string {
	var substrings []string
	for i := 0; i < len(line); i += length {
		if i+length >= len(line) {
			substrings = append(substrings, line[i:])
		} else {
			substrings = append(substrings, line[i:i+length])
		}
	}
	return substrings
}

func compareAndUpdateInstruction(instruction string, partToCompare string) (bool, string) {
	newInstruction := instruction
	for i := range instruction {
		if i >= len(partToCompare) {
			break
		}
		if instruction[i] != '?' && partToCompare[i] != '?' && instruction[i] != partToCompare[i] {
			return false, ""
		} else if instruction[i] == '?' && partToCompare[i] != '?' {
			newInstruction = fmt.Sprintf("%s%s%s", newInstruction[0:i], string(partToCompare[i]), newInstruction[i+1:])
		}
	}
	return true, newInstruction
}

func checkBarcode(barcode string) int {
	for i := 1; i <= len(barcode); i++ {
		substrings := cutBarcodeIntoParts(barcode, i)
		instruction := substrings[0]
		doable := true
		checkedSubstrings := 1
		for j := 1; j < len(substrings); j++ {
			doable, instruction = compareAndUpdateInstruction(instruction, substrings[j])
			if !doable {
				break
			}
			checkedSubstrings++
		}
		if doable && checkedSubstrings == len(substrings) {
			return len(instruction)
		}
	}
	return -1
}

func main() {
	start := time.Now()
	inputFile, err := os.Open("input")
	checkError(err)

	part1 := 0
	part2barcode := ""
	scanner := bufio.NewScanner(inputFile)
	for scanner.Scan() {
		line := scanner.Text()
		part1 += checkBarcode(line)
		part2barcode = fmt.Sprintf("%s%s", part2barcode, line)
	}

	fmt.Printf("Part1: %d\n", part1)
	fmt.Printf("Part2: %d\n", checkBarcode(part2barcode))
	fmt.Printf("Total time elapsed: %dms\n", time.Since(start).Milliseconds())
}
