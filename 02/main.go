package main

import (
	"cmp"
	"fmt"
	"slices"

	"aoc/utils"
)

const WAYPOINT_COUNT = 6

type Waypoint uint8

const (
	WaypointRed Waypoint = iota
	WaypointOrange
	WaypointYellow
	WaypointGreen
	WaypointBlue
	WaypointViolet
)

func main() {
	input := utils.ReadLines("02", "long.txt", "")

	waypoints := make([]Waypoint, len(input))

	for i, letter := range input {
		waypoints[i] = convertLetterToWaypoint(letter)
	}

	fmt.Println("Part1:", WaypointRed.calculateDistance(waypoints))

	slices.SortFunc(waypoints, func(a, b Waypoint) int {
		return cmp.Compare(
			WaypointRed.distanceTo(b),
			WaypointRed.distanceTo(a),
		)
	})

	fmt.Println("Part2:", WaypointRed.calculateDistance(waypoints))
}

func (w Waypoint) calculateDistance(waypoints []Waypoint) uint32 {
	var distance uint32

	for _, next := range waypoints {
		distance += w.distanceTo(next)
		w = next
	}

	return distance
}

func (w Waypoint) distanceTo(next Waypoint) uint32 {
	return uint32((next-w+WAYPOINT_COUNT-1)%WAYPOINT_COUNT) + 1
}

func convertLetterToWaypoint(letter string) Waypoint {
	switch letter {
	case "r":
		return WaypointRed
	case "o":
		return WaypointOrange
	case "y":
		return WaypointYellow
	case "g":
		return WaypointGreen
	case "b":
		return WaypointBlue
	case "v":
		return WaypointViolet
	}

	panic(fmt.Sprintf("Unknown waypoint: \"%s\"", letter))
}
