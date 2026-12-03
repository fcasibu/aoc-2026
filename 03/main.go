package main

import (
	"fmt"

	"aoc/utils"
)

func main() {
	input := utils.ReadLines("03", "long.txt", "\n")

	rows := len(input)
	cols := len(input[0])

	part1 := 0
	part2 := 0
	for r := range rows {
		for c := range cols {
			c1 := input[r][c]
			if c1 == '.' {
				continue
			}

			for sr := 0; sr <= c; sr++ {
				maxColSteps := min(cols-1-c, rows-1-r-sr)
				for sc := 1; sc <= maxColSteps; sc++ {
					c2 := input[r+sr][c+sc]
					c3 := input[r+sr+sc][c+sc-sr]
					c4 := input[r+sc][c-sr]

					if c1 == c2 && c2 == c3 && c3 == c4 {
						// grid- aligned squares
						if sr == 0 {
							part1 += 1
						}

						part2 += 1
					}
				}
			}
		}
	}

	fmt.Println("Part1:", part1)
	fmt.Println("Part2:", part2)
}
