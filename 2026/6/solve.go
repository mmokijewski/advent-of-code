package main

import (
	"bufio"
	"fmt"
	"math"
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

func findNextDiagonal(lightMap map[int][]int, currentPath []int, previousNeighbors []int) (int, []int) {
	currentPoint := currentPath[len(currentPath)-1]
	var nextPoint int
	// find neighbor points
	var neighborPoints []int
	for k, v := range lightMap {
		if slices.Contains(v, currentPoint) && !slices.Contains(previousNeighbors, k) {
			neighborPoints = append(neighborPoints, k)
		}
		if len(neighborPoints) == 2 {
			break
		}
	}
	// find common point for neighbor points
	for _, v := range lightMap[neighborPoints[0]] {
		if slices.Contains(lightMap[neighborPoints[1]], v) && v != currentPoint {
			nextPoint = v
		}
	}
	return nextPoint, neighborPoints
}

func main() {
	start := time.Now()
	inputFile, err := os.Open("input")
	checkError(err)

	lightMap := make(map[int][]int)

	scanner := bufio.NewScanner(inputFile)
	for scanner.Scan() {
		line := scanner.Text()
		dashSeparated := strings.Split(line, "-")
		leftNumber, _ := strconv.Atoi(dashSeparated[0])
		rightNumbersStr := strings.Split(dashSeparated[1], ",")
		for _, numString := range rightNumbersStr {
			num, _ := strconv.Atoi(numString)
			lightMap[leftNumber] = append(lightMap[leftNumber], num)
			lightMap[num] = append(lightMap[num], leftNumber)
		}

	}
	var startPoint int
	for k, v := range lightMap {
		// find any corner
		if len(v) == 2 {
			startPoint = k
			break
		}
	}

	var expectedPathLength int
	squareSize := int(math.Sqrt(float64(len(lightMap))))
	if squareSize%2 == 1 {
		expectedPathLength = (squareSize / 2) + 1
	} else {
		expectedPathLength = squareSize / 2
	}

	currentPath := append([]int{}, startPoint)
	var previousNeighbors []int
	for i := 1; i < expectedPathLength; i++ {
		nextPoint, nextNeighbors := findNextDiagonal(lightMap, currentPath, previousNeighbors)
		currentPath = append(currentPath, nextPoint)
		previousNeighbors = append([]int{}, nextNeighbors...)
	}
	centerPoint := currentPath[len(currentPath)-1]

	fmt.Printf("Part1: %d\n", centerPoint)
	fmt.Printf("Total time elapsed: %dms\n", time.Since(start).Milliseconds())
}
