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

type Forest []string

func getSquares(forest Forest, forestSize int, squareSize int) int {
	squares := 0
	squareSize--

	for i := range forestSize {
		if i+squareSize >= forestSize {
			break
		}
		for j := range forestSize {
			if j+squareSize >= forestSize {
				break
			}
			isSquare := string(forest[i][j]) == "#" &&
				string(forest[i+squareSize][j]) == "#" &&
				string(forest[i][j+squareSize]) == "#" &&
				string(forest[i+squareSize][j+squareSize]) == "#"
			if isSquare {
				squares++
			}
		}
	}
	return squares
}

func partOne(content []string) {
	squares := 0
	for squareSize := range len(content) + 1 {
		if squareSize == 0 || squareSize == 1 {
			continue
		}
		squares += getSquares(content, len(content), squareSize)
	}
	fmt.Println(squares)
}

func main() {
	content, err := getContent("input.txt")
	if err != nil {
		fmt.Println(err)
	}

	partOne(content)
}
