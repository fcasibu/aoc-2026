package main

import (
	"fmt"
	"strings"

	"aoc/utils"
)

type Graph[T comparable] struct {
	adj map[T]map[T]T
}

func NewGraph[T comparable]() *Graph[T] {
	return &Graph[T]{adj: map[T]map[T]T{}}
}

func (g *Graph[T]) AddVertex(v T) {
	if _, exists := g.adj[v]; !exists {
		g.adj[v] = map[T]T{}
	}
}

func (g *Graph[T]) AddEdge(u, v T) {
	if u == v {
		return
	}

	g.AddVertex(u)
	g.AddVertex(v)
	g.adj[u][v] = v
	g.adj[v][u] = u
}

func (g *Graph[T]) BFS(start T) map[T]int {
	queue := []T{start}
	distances := map[T]int{start: 0}

	for len(queue) > 0 {
		el := queue[0]
		queue = queue[1:]

		for k := range g.adj[el] {
			if _, exists := distances[k]; exists {
				continue
			}

			queue = append(queue, k)
			distances[k] = distances[el] + 1
		}
	}

	return distances
}

func (g *Graph[T]) BFS2(start T, end T) int {
	queue := []T{start}
	distances := map[T]int{start: 0}

	for len(queue) > 0 {
		el := queue[0]
		queue = queue[1:]

		if el == end {
			return distances[el]
		}

		for k := range g.adj[el] {
			if _, exists := distances[k]; exists {
				continue
			}

			distances[k] = distances[el] + 1
			queue = append(queue, k)
		}
	}

	return -1
}

func main() {
	input := utils.ReadLines("06", "long.txt", "\n")
	graph := NewGraph[string]()

	for _, line := range input {
		a, b, _ := strings.Cut(line, "-")
		for el := range strings.SplitSeq(b, ",") {
			graph.AddEdge(a, el)
		}
	}

	corners := []string{}

	for k := range graph.adj {
		if len(graph.adj[k]) == 2 {
			corners = append(corners, k)
		}

		if len(corners) > 2 {
			break
		}
	}

	utils.Assert(len(corners) == 3, "should always contain 3")

	A := graph.BFS(corners[0])
	B := graph.BFS(corners[1])
	C := graph.BFS(corners[2])

	middle := ""
	for k, v := range A {
		if v == B[k] && B[k] == C[k] {
			middle = k
		}
	}

	fmt.Println("Part1:", middle)

	P := A
	Q := B
	n := A[corners[1]]

	if d := A[corners[2]]; d < n {
		Q = C
		n = d
	}

	coords := map[string][2]int{}

	for k, dp := range P {
		dq := Q[k]
		x := (dp - dq + n) / 2
		y := dp - x
		coords[k] = [2]int{x, y}
	}

	a := coords["1"]
	b := coords["2"]
	c := coords["3"]
	target := coords["2026"]

	for _, swap := range []bool{false, true} {
		for _, sx := range []int{-1, 1} {
			for _, sy := range []int{-1, 1} {
				transform := func(p [2]int) [2]int {
					x := p[0] - a[0]
					y := p[1] - a[1]

					if swap {
						x, y = y, x
					}

					return [2]int{
						47 + sx*x,
						30 + sy*y,
					}
				}

				if transform(b) != [2]int{29, 59} {
					continue
				}

				if transform(c) != [2]int{56, 35} {
					continue
				}

				result := transform(target)
				fmt.Printf("Part2: %d,%d\n", result[0], result[1])
				return
			}
		}
	}
}
