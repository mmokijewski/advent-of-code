package main

import (
	"bufio"
	"fmt"
	"math"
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
	start := time.Now()
	inputFile, err := os.Open("input")
	checkError(err)

	var board [][]string

	scanner := bufio.NewScanner(inputFile)
	y := 0
	for scanner.Scan() {
		line := scanner.Text()
		var currentLineArray []string
		for _, sign := range strings.Split(line, "") {
			currentLineArray = append(currentLineArray, sign)
		}
		board = append(board, currentLineArray)
		y++
	}

	part1 := 0
	boardSize := len(board)
	for x, line := range board {
		for y, field := range line {
			if field == "#" {
				maxPossibleSize := math.Min(float64(boardSize-x+1), float64(boardSize-y+1))
				for i := range int(maxPossibleSize) {
					if i == 0 || i == 1 {
						continue
					}
					potentialSquareSize := i - 1
					if board[x+potentialSquareSize][y] == "#" && board[x][y+potentialSquareSize] == "#" && board[x+potentialSquareSize][y+potentialSquareSize] == "#" {
						part1++
					}
				}
			}
		}
	}

	fmt.Printf("Part1: %d\n", part1)
	fmt.Printf("Total time elapsed: %dms\n", time.Since(start).Milliseconds())
}
