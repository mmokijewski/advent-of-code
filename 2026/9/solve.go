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

func fieldExists(board [][]string, x int, y int) (string, bool) {
	boardHeight := len(board)
	boardWidth := len(board[0])
	if x >= 0 && x < boardWidth && y >= 0 && y < boardHeight {
		return board[y][x], true
	}
	return "", false
}

func readyForAboveVertical(trace string) bool {
	if trace == "|" || trace == "L" || trace == "J" || trace == "." {
		return true
	}
	return false
}

func readyForBelowVertical(trace string) bool {
	if trace == "|" || trace == "F" || trace == "7" || trace == "." {
		return true
	}
	return false
}

func readyForRightHorizontal(trace string) bool {
	if trace == "-" || trace == "F" || trace == "L" || trace == "." {
		return true
	}
	return false
}

func readyForLeftHorizontal(trace string) bool {
	if trace == "-" || trace == "7" || trace == "J" || trace == "." {
		return true
	}
	return false
}

func calculatePrintingTime(trace string, x int, y int) int {
	var multiplier int
	switch trace {
	case "|":
		multiplier = 2
	case "-":
		multiplier = 3
	case "F":
		multiplier = 5
	case "7":
		multiplier = 7
	case "L":
		multiplier = 11
	case "J":
		multiplier = 13
	}
	return multiplier * (1 + y + 1000*x)
}

func canBeReplaced(board [][]string, x int, y int) (bool, string) {
	left, leftExists := fieldExists(board, x-1, y)
	right, rightExists := fieldExists(board, x+1, y)
	above, aboveExists := fieldExists(board, x, y-1)
	below, belowExists := fieldExists(board, x, y+1)

	sthMatches := 0
	var newTrace string
	for _, trace := range []string{"|", "-", "F", "7", "L", "J"} {
		switch trace {
		case "|":
			if aboveExists && belowExists && readyForBelowVertical(above) && readyForAboveVertical(below) {
				newTrace = "|"
				sthMatches++
				if above != "." && below != "." {
					return true, newTrace
				}
			}
		case "-":
			if leftExists && rightExists && readyForRightHorizontal(left) && readyForLeftHorizontal(right) {
				newTrace = "-"
				sthMatches++
				if left != "." && right != "." {
					return true, newTrace
				}
			}
		case "F":
			if belowExists && rightExists && readyForAboveVertical(below) && readyForLeftHorizontal(right) {
				newTrace = "F"
				sthMatches++
				if below != "." && right != "." {
					return true, newTrace
				}
			}
		case "7":
			if belowExists && leftExists && readyForAboveVertical(below) && readyForRightHorizontal(left) {
				newTrace = "7"
				sthMatches++
				if below != "." && left != "." {
					return true, newTrace
				}
			}
		case "L":
			if aboveExists && rightExists && readyForBelowVertical(above) && readyForLeftHorizontal(right) {
				newTrace = "L"
				sthMatches++
				if above != "." && right != "." {
					return true, newTrace
				}
			}
		case "J":
			if aboveExists && leftExists && readyForBelowVertical(above) && readyForRightHorizontal(left) {
				newTrace = "J"
				sthMatches++
				if above != "." && left != "." {
					return true, newTrace
				}
			}
		}
	}

	if sthMatches == 1 {
		return true, newTrace
	}
	return false, "x"
}

func main() {
	timeStart := time.Now()
	inputFile, err := os.Open("input")
	checkError(err)

	part1, boardWidth, boardHeight := 0, 0, 0
	var board [][]string

	scanner := bufio.NewScanner(inputFile)
	for scanner.Scan() {
		line := scanner.Text()
		if boardWidth == 0 {
			boardWidth = len(line)
		}
		var lineToAppend []string
		for _, field := range line {
			lineToAppend = append(lineToAppend, string(field))
		}
		board = append(board, lineToAppend)
		boardHeight++
	}

	sthReplaced := true
	i := 1
	for sthReplaced {
		sthReplaced = false
		for y, line := range board {
			for x, field := range line {
				if field == "." {
					canBeReplaced, newTrace := canBeReplaced(board, x, y)
					if canBeReplaced {
						board[y][x] = newTrace
						part1 += calculatePrintingTime(newTrace, x, y)
						sthReplaced = true
					}
				} else if field != "#" && i == 1 {
					part1 += calculatePrintingTime(field, x, y)
				}
			}
		}
		i++
	}

	fmt.Printf("Part1: %d\n", part1)
	fmt.Printf("Total time elapsed: %dms\n", time.Since(timeStart).Milliseconds())
}
