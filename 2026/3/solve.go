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

type point struct {
	x int
	y int
}

func main() {
	start := time.Now()
	inputFile, err := os.Open("input")
	checkError(err)

	var board [][]string

	scanner := bufio.NewScanner(inputFile)
	for scanner.Scan() {
		line := scanner.Text()
		var currentLineArray []string
		for _, sign := range strings.Split(line, "") {
			currentLineArray = append(currentLineArray, sign)
		}
		board = append(board, currentLineArray)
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

	part2 := 0
	for x, line := range board {
		for y, field := range line {
			if field == "#" {
				maxRight := boardSize - y + 1
				maxDown := boardSize - x + 1
				for i := 1; i <= maxDown; i++ {
					for j := 1; i <= maxRight; j++ {
						// potential points
						point1 := point{x + j, y + i}
						point2 := point{x + j + i, y + i - j}
						point3 := point{x + i, y - j}
						// validate if potential points are on the board
						if point1.y < 0 || point2.y < 0 || point3.y < 0 || point1.y >= boardSize || point2.y >= boardSize || point3.y >= boardSize || point1.x < 0 || point2.x < 0 || point3.x < 0 || point1.x >= boardSize || point2.x >= boardSize || point3.x >= boardSize {
							break
						}

						if board[point1.x][point1.y] == "#" && board[point2.x][point2.y] == "#" && board[point3.x][point3.y] == "#" {
							part2++
						}
					}
				}
			}
		}
	}

	fmt.Printf("Part1: %d\n", part1)
	fmt.Printf("Part2: %d\n", part1+part2)
	fmt.Printf("Total time elapsed: %dms\n", time.Since(start).Milliseconds())
}
