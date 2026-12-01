package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"
)

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}

type keyValue struct {
	Key   int
	Value int
}

func main() {
	start := time.Now()
	inputFile, err := os.Open("input")
	checkError(err)

	idsMap := make(map[int]int)
	var idsMapStruct []keyValue

	scanner := bufio.NewScanner(inputFile)
	for scanner.Scan() {
		line := scanner.Text()
		num, _ := strconv.Atoi(line)
		idsMap[num] += 1
	}

	for k, v := range idsMap {
		idsMapStruct = append(idsMapStruct, keyValue{k, v})
	}

	sort.Slice(idsMapStruct, func(i int, j int) bool {
		return idsMapStruct[i].Value > idsMapStruct[j].Value
	})

	structLength := len(idsMapStruct)

	fmt.Printf("Part1: %d\n", idsMapStruct[0].Key*idsMapStruct[1].Key*idsMapStruct[2].Key)
	fmt.Printf("Part2: %d\n", idsMapStruct[structLength-1].Key*idsMapStruct[structLength-2].Key*idsMapStruct[structLength-3].Key)
	fmt.Printf("Total time elapsed: %dms\n", time.Since(start).Milliseconds())
}
