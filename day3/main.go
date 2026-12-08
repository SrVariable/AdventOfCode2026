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

type Point struct {
	x int
	y int
}

func (p Point) Equals(p2 Point) bool {
	return p.x == p2.x && p.y == p2.y
}

type Square struct {
	a Point
	b Point
	c Point
	d Point
}

func (s Square) Equals(s2 Square) bool {
	return s.a.Equals(s2.a) &&
		s.b.Equals(s2.b) &&
		s.c.Equals(s2.c) &&
		s.d.Equals(s2.d)
}

type Squares []Square

func (ss Squares) Contains(s2 Square) bool {
	for _, s := range ss {
		if s.Equals(s2) {
			return true
		}
	}
	return false
}

var squares Squares

func countSquares(forest Forest, forestSize, squareSize, rotation int) int {
	squareAmount := 0
	squareSize--

	for i := range forestSize {
		if i+squareSize >= forestSize {
			break
		}
		for j := range forestSize {
			if j+rotation >= forestSize ||
				i+squareSize-rotation < 0 ||
				(i+rotation >= forestSize || j+squareSize >= forestSize) ||
				(j+squareSize-rotation >= forestSize || j+squareSize-rotation < 0) {
				break
			}
			isRotatedSquare := string(forest[i][j+rotation]) == "#" && // left up
				string(forest[i+squareSize-rotation][j]) == "#" && // left down
				string(forest[i+rotation][j+squareSize]) == "#" && // right up
				string(forest[i+squareSize][j+squareSize-rotation]) == "#" // right down
			if isRotatedSquare {
				square := Square{
					Point{i, j + rotation},
					Point{i + squareSize - rotation, j},
					Point{i + rotation, j + squareSize},
					Point{i + squareSize, j + squareSize - rotation},
				}
				if squares.Contains(square) {
					continue
				}
				squareAmount++
				squares = append(squares, square)
			}
		}
	}
	return squareAmount
}

func partOne(content []string) {
	squareAmount := 0
	forest := make(Forest, len(content))
	for i, v := range content {
		forest[i] = Tree(v)
	}
	for squareSize := range len(forest) + 1 {
		if squareSize == 0 || squareSize == 1 {
			continue
		}
		squareAmount += countSquares(forest, len(forest), squareSize, 0)
	}
	fmt.Println(squareAmount)
}

func partTwo(content []string) {
	squareAmount := 0
	forest := make(Forest, len(content))
	for i, v := range content {
		forest[i] = Tree(v)
	}
	for squareSize := range len(forest) + 1 {
		if squareSize == 0 || squareSize == 1 {
			continue
		}
		for rotation := range len(forest) {
			squareAmount += countSquares(forest, len(forest), squareSize, rotation)
		}
	}
	fmt.Println(squareAmount)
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
