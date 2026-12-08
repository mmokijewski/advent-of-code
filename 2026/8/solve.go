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

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func main() {
	timeStart := time.Now()
	inputFile, err := os.Open("input")
	checkError(err)

	var seed string
	var start, length int
	scanner := bufio.NewScanner(inputFile)
	i := 0
	for scanner.Scan() {
		line := scanner.Text()
		if i == 0 {
			fmt.Sscanf(line, "Seed: %s", &seed)
		} else if i == 1 {
			fmt.Sscanf(line, "Password start: %d", &start)
		} else if i == 2 {
			fmt.Sscanf(line, "Password length: %d", &length)
		}
		i++
	}

	// Calculate how many operation are needed for part 2
	extendsNeededInPart2 := 0
	finalLengthInPart2 := len(seed)
	part2diff := 100000000000000
	for finalLengthInPart2 < start+part2diff+length {
		extendsNeededInPart2++
		finalLengthInPart2 = finalLengthInPart2 + extendsNeededInPart2
	}
	// Calculate length before last extend
	preFinalLength := finalLengthInPart2 - extendsNeededInPart2

	newPass := seed
	for i := 0; len(newPass) < 2*extendsNeededInPart2; i++ {
		appendPart := reverseString(newPass[i : 2*i+1])
		newPass = fmt.Sprintf("%s%s", newPass, appendPart)
	}

	copyPart2 := newPass[extendsNeededInPart2-1 : (2*(extendsNeededInPart2-1))+1]
	appendPart2 := reverseString(copyPart2)

	fmt.Printf("Part1: %s\n", newPass[start-1:start+length-1])
	fmt.Printf("Part2: %s\n", appendPart2[start+part2diff-preFinalLength-1:start+part2diff-preFinalLength+length-1])
	fmt.Printf("Total time elapsed: %dms\n", time.Since(timeStart).Milliseconds())
}
