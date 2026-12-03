package main

import (
	"fmt"

	"aoc/utils"
)

func main() {
	input := utils.ReadLines("03", "long.txt", "\n")

	rows := len(input)
	cols := len(input[0])
	squares := 0

	for r := range rows {
		for c := range cols {
			// TL
			c1 := input[r][c]
			if c1 == '.' {
				continue
			}

			maxColSteps := cols - 1 - c
			for s := 1; s <= maxColSteps; s++ {
				if r+s >= rows {
					break
				}

				// TR
				c2 := input[r][c+s]
				// BL
				c3 := input[r+s][c]
				// BR
				c4 := input[r+s][c+s]

				if c1 == c2 && c2 == c3 && c3 == c4 {
					squares += 1
				}
			}
		}
	}

	fmt.Println("Part1:", squares)

	squares = 0

	for r := range rows {
		for c := range cols {
			c1 := input[r][c]
			if c1 == '.' {
				continue
			}

			for sr := range rows {
				for sc := 1; sc < cols; sc++ {
					// c2
					if !inBound(rows, cols, r+sr, c+sc) {
						break
					}
					// c3
					if !inBound(rows, cols, r+sr+sc, c+sc-sr) {
						break
					}
					// c4
					if !inBound(rows, cols, r+sc, c-sr) {
						break
					}

					c2 := input[r+sr][c+sc]
					c3 := input[r+sr+sc][c+sc-sr]
					c4 := input[r+sc][c-sr]

					if c1 == c2 && c2 == c3 && c3 == c4 {
						squares += 1
					}
				}
			}
		}
	}

	fmt.Println("Part2:", squares)
}

func inBound(r, c, sr, sc int) bool {
	return sr >= 0 && sr < r && sc >= 0 && sc < c
}
