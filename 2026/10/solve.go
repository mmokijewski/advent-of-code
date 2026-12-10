package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"time"
)

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}

type point struct {
	x, y int
}

var directions = []point{
	{0, -1},
	{1, 0},
	{-1, 0},
	{0, 1},
}

func findPath(region [][]rune, visitedFields []point) (bool, int) {
	currentField := visitedFields[len(visitedFields)-1]
	if region[currentField.y][currentField.x] == 'S' {
		return true, len(visitedFields) - 1
	}

	for _, dir := range directions {
		nextPoint := point{currentField.x + dir.x, currentField.y + dir.y}
		nextField := region[nextPoint.y][nextPoint.x]
		if slices.Contains(visitedFields, nextPoint) || nextField == '#' {
			continue
		}
		if nextField == 'S' || nextField == '.' {
			var newVisitedFields []point
			newVisitedFields = append(newVisitedFields, visitedFields...)
			newVisitedFields = append(newVisitedFields, nextPoint)
			finished, pathLength := findPath(region, newVisitedFields)
			if finished {
				return true, pathLength
			}
		}
	}
	return false, -1
}

func findShortestPath(region [][]rune) int {
	var visitedFields []point
	for y, line := range region {
		for x, field := range line {
			if field == '@' {
				visitedFields = append(visitedFields, point{x, y})
			}
		}
	}
	_, pathLength := findPath(region, visitedFields)
	return pathLength
}

func getSubRegions(region [][]rune) [][][]rune {
	regionWidth := len(region[0])
	regionHeight := len(region)
	var subRegions [][][]rune
	var wallIndexes []int

	for x := range regionWidth {
		isWall := true
		for y := range regionHeight {
			if region[y][x] != '#' {
				isWall = false
				break
			}
		}
		if isWall {
			wallIndexes = append(wallIndexes, x)
		}
	}

	for i := range len(wallIndexes) - 1 {
		var subRegion [][]rune
		for y := range regionHeight {
			var subRegionLine []rune
			for x := wallIndexes[i]; x <= wallIndexes[i+1]; x++ {
				subRegionLine = append(subRegionLine, region[y][x])
			}
			subRegion = append(subRegion, subRegionLine)
		}
		subRegions = append(subRegions, subRegion)
	}

	return subRegions
}

func main() {
	timeStart := time.Now()
	inputFile, err := os.Open("input")
	checkError(err)

	var regions [][][]rune

	var currentRegion [][]rune
	scanner := bufio.NewScanner(inputFile)
	i := 0
	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			regions = append(regions, currentRegion)
			currentRegion = [][]rune{}
			i = 0
			continue
		}

		currentRegion = append(currentRegion, []rune{})
		for _, field := range line {
			currentRegion[i] = append(currentRegion[i], field)
		}
		i++
	}
	regions = append(regions, currentRegion)

	part1 := 1
	for _, region := range regions {
		regionResult := 0
		subRegions := getSubRegions(region)
		for _, subRegion := range subRegions {
			regionResult += findShortestPath(subRegion)
		}
		part1 *= regionResult
	}

	fmt.Printf("Part1: %d\n", part1)
	fmt.Printf("Total time elapsed: %dms\n", time.Since(timeStart).Milliseconds())
}
