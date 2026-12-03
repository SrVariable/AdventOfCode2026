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

func partOne(content []string) error {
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
	return nil
}

func main() {
	content, err := getContent("input.txt")
	if err != nil {
		fmt.Println(err)
	}

	if err := partOne(content); err != nil {
		fmt.Println(err)
	}
}
