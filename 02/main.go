package main

import (
	"cmp"
	"fmt"
	"slices"

	"aoc/utils"
)

var WAYPOINT_COUNT Waypoint = 6

type Waypoint uint8

const (
	WaypointUnknown Waypoint = iota
	WaypointRed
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

	fmt.Println("Part1:", calculateDistance(WaypointRed, waypoints))

	slices.SortFunc(waypoints, func(a, b Waypoint) int {
		return cmp.Compare(
			getDistanceToNextWaypoint(WaypointRed, b),
			getDistanceToNextWaypoint(WaypointRed, a),
		)
	})

	fmt.Println("Part2:", calculateDistance(WaypointRed, waypoints))
}

func calculateDistance(start Waypoint, waypoints []Waypoint) uint32 {
	var distance uint32
	current := start

	for _, next := range waypoints {
		distance += getDistanceToNextWaypoint(current, next)
		current = next
	}

	return distance
}

func getDistanceToNextWaypoint(current Waypoint, instruction Waypoint) uint32 {
	return uint32((instruction-current+WAYPOINT_COUNT-1)%WAYPOINT_COUNT) + 1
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
	default:
		return WaypointUnknown
	}
}
