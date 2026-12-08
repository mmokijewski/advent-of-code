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

	newPass := seed
	for i := 0; len(newPass) < start+length; i++ {
		copyPart := newPass[i : 2*i+1]
		for k := range copyPart {
			newPass = fmt.Sprintf("%s%c", newPass, copyPart[len(copyPart)-1-k])
		}
	}

	fmt.Printf("Part1: %s\n", newPass[start-1:start+length-1])
	fmt.Printf("Total time elapsed: %dms\n", time.Since(timeStart).Milliseconds())
}
