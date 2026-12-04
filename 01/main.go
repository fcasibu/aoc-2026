package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"

	"aoc/utils"
)

func main() {
	input := utils.ReadLines("01", "long.txt", "\n")
	idMap := parseInput(input)

	fmt.Println("Part1:", getCommonIdsResult(idMap, func(a, b int) int {
		return idMap[b] - idMap[a]
	}))
	fmt.Println("Part2:", getCommonIdsResult(idMap, func(a, b int) int {
		return idMap[a] - idMap[b]
	}))

}

func getCommonIdsResult(idMap map[int]int, cmp func(a, b int) int) int {
	keys := slices.Collect(maps.Keys(idMap))
	slices.SortFunc(keys, cmp)
	utils.Assert(len(keys) >= 3, "keys len cannot be less than 3")
	return keys[0] * keys[1] * keys[2]
}

func parseInput(input []string) map[int]int {
	idMap := make(map[int]int)

	for _, strNum := range input {
		num, err := strconv.Atoi(strNum)
		utils.Assert(err == nil, "input can only have numbers")

		idMap[num] += 1
	}

	return idMap
}
