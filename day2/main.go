package main

import (
	"fmt"
	"os"
	"strings"
)

func getContent(inputPath string) ([]string, error) {
	rawContent, err := os.ReadFile(inputPath)
	if err != nil {
		return nil, err
	}

	content := strings.Split(string(rawContent), "\n")
	if content[len(content)-1] == "" {
		content = content[:len(content)-1]
	}

	return content, nil
}

func partOne(content []string) {
	waypoints := map[string]int{
		"r": 6, // Since the pattern is roygbv, the distance from r to r is 6
		"o": 5,
		"y": 4,
		"g": 3,
		"b": 2,
		"v": 1,
	}
	instructions := content[0]
	distance := 0
	currentPos := "r"

	for _, c := range instructions {
		instruction := string(c)
		distance += waypoints[currentPos] - waypoints[instruction]
		if waypoints[instruction] >= waypoints[currentPos] {
			distance += len(waypoints)
		}
		currentPos = instruction
	}

	fmt.Println(distance)
}

func partTwo(content []string) {
	waypoints := map[string]int{
		"r": 6, // Since the pattern is roygbv, the distance from r to r is 6
		"o": 5,
		"y": 4,
		"g": 3,
		"b": 2,
		"v": 1,
	}
	instructions := content[0]
	distance := 0
	currentPos := "r"
	waypointCount := map[string]int{}
	for _, c := range instructions {
		instruction := string(c)
		waypointCount[instruction]++
	}

	// The best distance order is the string in reverse, keeping the first waypoint
	bestWaypointOrder := "rvbgyo"

	// rybryb -> rrbbyy
	// ((6 - 6 + 6) + 6*1) + ((6-2) + 6*1) + ((2 - 4 + 6) + 6*1)
	// 12 + 10 + 10 = 32
	// So basically the formula is the distance from 'currentPos' to 'waypoint' + 6 * (amount of 'waypoint' - 1)
	for _, c := range bestWaypointOrder {
		waypoint := string(c)
		if waypointCount[waypoint] == 0 {
			continue
		}
		first := waypoints[currentPos] - waypoints[waypoint]
		if waypoints[waypoint] >= waypoints[currentPos] {
			first += 6
		}
		distance += first + 6*(waypointCount[waypoint]-1)
		currentPos = waypoint
	}
	fmt.Println(distance)
}

func main() {
	content, err := getContent("input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	partOne(content)
	partTwo(content)
}
