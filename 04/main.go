package main

import (
	"fmt"
	"strings"

	"aoc/utils"
)

func main() {
	input := utils.ReadLines("04", "long.txt", "\n")

	total := 0

	for _, barcode := range input {
		total += minInstructions(barcode)
	}

	fmt.Println("Part1:", total)
	fmt.Println("Part2:", minInstructions(strings.Join(input, "")))
}

func minInstructions(barcode string) int {
	maxPossibleInstructions := len(barcode)

	for i := 1; i < maxPossibleInstructions; i++ {
		if isValidInstruction(barcode, i) {
			return i
		}
	}

	return maxPossibleInstructions
}

func isValidInstruction(barcode string, instructionLength int) bool {
	instructions := make([]rune, instructionLength)

	for i, color := range barcode {
		if color == '?' {
			continue
		}

		instructionIndex := i % instructionLength
		if instructions[instructionIndex] != 0 && instructions[instructionIndex] != color {
			return false
		}

		instructions[instructionIndex] = color
	}

	return true
}
