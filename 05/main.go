package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"aoc/utils"
)

type Op func(int) int

func main() {
	input := utils.ReadLines("05", "long.txt", " ")

	ops := make([]Op, len(input))
	for i, s := range input {
		// []
		ops[i] = parseOperation(s[1 : len(s)-1])
	}

	fmt.Println("Part1:", solve(ops, 3, math.MaxInt))
	fmt.Println("Part2:", solve(ops, math.MaxInt, 9999))
}

func parseOperation(op string) Op {
	if strings.HasPrefix(op, "*") {
		n := atoi(op[1:])
		return func(v int) int { return v * n }
	}

	if strings.HasPrefix(op, "/") {
		n := atoi(op[1:])
		utils.Assert(n != 0, "should not contain any zero")
		return func(v int) int { return v / n }
	}

	if strings.Contains(op, "->") {
		a, b, _ := strings.Cut(op, "->")
		return func(v int) int {
			return atoi(strings.ReplaceAll(strconv.Itoa(v), a, b))
		}
	}

	if op == "oct" {
		return func(v int) int {
			return atoi(strconv.FormatInt(int64(v), 8))
		}
	}
	if op == "bksp" {
		return func(v int) int { return v / 10 }
	}

	return func(v int) int { return atoi(strconv.Itoa(v) + op) }
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func solve(ops []Op, maxButtonPRess, maxValue int) int {
	visited := map[int]bool{}
	curr := []int{0}
	sum := 0

	for i := 0; i < maxButtonPRess && len(curr) > 0; i++ {
		var next []int

		for _, s := range curr {
			for _, op := range ops {
				result := op(s)

				if result > maxValue {
					continue
				}

				if visited[result] {
					continue
				}

				visited[result] = true
				next = append(next, result)
				sum += result
			}
		}

		curr = next
	}

	return sum
}
