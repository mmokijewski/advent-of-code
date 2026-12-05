package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}

func click(buttons []string, currentResults []string, maxClicks int, currentClick int) []int {
	if currentClick == maxClicks {
		var finalResults []int
		for _, v := range currentResults {
			finalResult, _ := strconv.Atoi(v)
			finalResults = append(finalResults, finalResult)
		}
		return finalResults
	}

	var newResults []string
	for _, v := range currentResults {
		for _, button := range buttons {
			var newResult string
			currentResultInt, _ := strconv.Atoi(v)
			if button == "bksp" {
				if len(v) == 1 {
					newResult = "0"
				} else {
					newResult = v[:len(v)-1]
				}
			} else if button == "oct" {
				newResult = fmt.Sprintf("%o", currentResultInt)
			} else if button[0] == '/' {
				divider, _ := strconv.Atoi(button[1:])
				newResult = strconv.Itoa(currentResultInt / divider)
			} else if button[0] == '*' {
				multiplier, _ := strconv.Atoi(button[1:])
				newResult = strconv.Itoa(currentResultInt * multiplier)
			} else if strings.Contains(button, "->") {
				split := strings.Split(button, "->")
				left := split[0]
				right := split[1]
				for _, sign := range v {
					if string(sign) == left {
						newResult = fmt.Sprintf("%s%s", newResult, right)
					} else {
						newResult = fmt.Sprintf("%s%s", newResult, string(sign))
					}
				}
			} else {
				if v == "0" {
					newResult = button
				} else {
					newResult = fmt.Sprintf("%s%s", v, button)
				}
			}
			if !slices.Contains(newResults, newResult) {
				newResults = append(newResults, newResult)
			}
		}
	}
	return click(buttons, newResults, maxClicks, currentClick+1)
}

func main() {
	start := time.Now()
	inputFile, err := os.Open("input")
	checkError(err)

	part1 := 0

	scanner := bufio.NewScanner(inputFile)
	scanner.Scan()
	input := scanner.Text()
	var buttons []string
	for _, v := range strings.Fields(input) {
		buttons = append(buttons, v[1:len(v)-1])
	}

	results := click(buttons, []string{"0"}, 3, 0)
	for _, result := range results {
		part1 += result
	}

	fmt.Printf("Part1: %d\n", part1)
	fmt.Printf("Total time elapsed: %dms\n", time.Since(start).Milliseconds())
}
