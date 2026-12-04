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

type Tree []byte
type Forest []Tree
type Point struct{
	x int
	y int
}
func (p Point) Equals(p2 Point) bool {
	return p.x == p2.x && p.y == p2.y
}

type SquarePosition struct{
	a Point
	b Point
	c Point
	d Point
}

var squarePositions []SquarePosition
func isRepeatedPosition(s2 SquarePosition) bool {
	for _, s := range squarePositions {
		if s.a.Equals(s2.a) &&
			s.b.Equals(s2.b) &&
			s.c.Equals(s2.c) &&
			s.d.Equals(s2.d) {
				return true
		}
	}
	return false
}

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
				squarePosition := SquarePosition{
					Point{i, j},
					Point{i+squareSize, j},
					Point{i, j+squareSize},
					Point{i+squareSize, j+squareSize},
				}
				if isRepeatedPosition(squarePosition) {
					continue
				}
				squares++
				squarePositions = append(squarePositions, squarePosition)
			}
		}
	}
	return squares
}

func partOne(content []string) {
	squares := 0
	forest := make(Forest, len(content))
	for i, v := range content {
		forest[i] = Tree(v)
	}
	for squareSize := range len(forest) + 1 {
		if squareSize == 0 || squareSize == 1 {
			continue
		}
		squares += getSquares(forest, len(forest), squareSize)
	}
	fmt.Println(squares)
}

func getAllSquares(forest Forest, forestSize, squareSize, rotation int) int {
	squares := 0
	squareSize--

	for i := range forestSize {
		if i+squareSize >= forestSize {
			break
		}
		for j := range forestSize {
			if (j+squareSize-rotation >= forestSize || j+squareSize-rotation < 0) ||
				j+rotation >= forestSize ||
				i+squareSize-rotation < 0 ||
				i+rotation >= forestSize ||
				j+squareSize >= forestSize {
				break
			}
			isRotatedSquare := string(forest[i][j+rotation]) == "#" &&      // left up
				string(forest[i+squareSize-rotation][j]) == "#" &&          // left down
				string(forest[i+rotation][j+squareSize]) == "#" &&          // up right
				string(forest[i+squareSize][j+squareSize-rotation]) == "#"  // down right
			if isRotatedSquare {
				squarePosition := SquarePosition{
					Point{i, j+rotation},
					Point{i+squareSize-rotation, j},
					Point{i+rotation, j+squareSize},
					Point{i+squareSize, j+squareSize-rotation},
				}
				if isRepeatedPosition(squarePosition) {
					continue
				}
				squares++
				squarePositions = append(squarePositions, squarePosition)
			}
		}
	}
	return squares
}

// TODO(srvariable): Refactor this spaghetti
func partTwo(content []string) {
	squares := 0
	forest := make(Forest, len(content))
	for i, v := range content {
		forest[i] = Tree(v)
	}
	for squareSize := range len(forest) + 1 {
		if squareSize == 0 || squareSize == 1 {
			continue
		}
		squares += getSquares(forest, len(forest), squareSize)
		for rotation := range len(forest) {
			squares += getAllSquares(forest, len(forest), squareSize, rotation)
		}
	}
	fmt.Println(squares)
}

func main() {
	content, err := getContent("input.txt")
	if err != nil {
		fmt.Println(err)
	}

	partOne(content)
	partTwo(content)
}
