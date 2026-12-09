package main

import (
	"fmt"
	"math"
	"os"
	"slices"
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

func getNumbers(instruction string) (string, []string) {
	numbers := strings.Split(instruction, "-")
	return numbers[0], strings.Split(numbers[1], ",")
}

type Nodes []string
type NodePair struct{
	Key   string
	Values Nodes
}

func getNextCorner(v1, v2, traversed Nodes) string {
	for i := range v1 {
		for j := range v2 {
			if !slices.Contains(traversed, v1[i]) && v1[i] == v2[j] {
				return v1[i]
			}
		}
	}
	panic("unreachable")
}

func getMiddle(connections map[string]Nodes) string {
	// NOTE(srvariable): So basically the length of connections is the area of a square
	// which is its side squared (area=side*side), so the side length is the square root
	// of area, and the middle is located in side/2
	distance := int(math.Sqrt(float64(len(connections))) / 2)
	corner := NodePair{}
	for i := range connections {
		if len(connections[i]) == 2 {
			corner = NodePair{
				Key: i,
				Values: connections[i],
			}
			break
		}
	}

	traversed := Nodes{}
	for range distance {
		traversed = append(traversed, corner.Key)
		for _, value := range corner.Values {
			if !slices.Contains(traversed, value) {
				traversed = append(traversed, value)
			}
		}

		key := getNextCorner(connections[corner.Values[0]], connections[corner.Values[1]], traversed)
		values := Nodes{}
		for _, value := range connections[key] {
			if !slices.Contains(traversed, value) {
				values = append(values, value)
			}
		}

		corner = NodePair{
			Key: key,
			Values: values,
		}
	}

	return corner.Key
}

func partOne(content []string) {
	connections := map[string]Nodes{}
	for _, instruction := range content {
		left, right := getNumbers(instruction)
		for i := range right {
			if !slices.Contains(connections[left], right[i]) {
				connections[left] = append(connections[left], right[i])
			}
			if !slices.Contains(connections[right[i]], left) {
				connections[right[i]] = append(connections[right[i]], left)
			}
		}
	}

	fmt.Println(getMiddle(connections))
}

func partTwo(content []string) {
}

func main() {
	content, err := getContent("example2.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	partOne(content)
	partTwo(content)
}
