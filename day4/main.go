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

type ColorBit int
const (
	unknown = 0
	r ColorBit = 1 << iota
	o
	y
	g
	b
	v
	magic = r | o | y | g | b | v
)

func isSingleInstruction(barcode string) bool {
	var bitSet ColorBit
	for _, c := range barcode {
		switch string(c) {
			case "r": {
				bitSet |= r
			}
			case "o": {
				bitSet |= o
			}
			case "y": {
				bitSet |= y
			}
			case "g": {
				bitSet |= g
			}
			case "b": {
				bitSet |= b
			}
			case "v": {
				bitSet |= v
			}
			default: {
				continue
			}
		}
	}

	return bitSet & magic == r ||
		bitSet & magic == o ||
		bitSet & magic == y ||
		bitSet & magic == g ||
		bitSet & magic == b ||
		bitSet & magic == v ||
		bitSet & magic == unknown
}

func isSameColor(c1, c2 string) bool {
	return c1 == c2 || c2 == "?"
}

type ImprovedBoolean int
const (
	no ImprovedBoolean = iota
	yes
	maybe
)

// NOTE(srvariable): So I was refactoring this loop:
//
//	for j, color := range pattern {
//		if i + j >= len(barcode) {
//			break
//		}
//		if !isSameColor(string(color), string(barcode[i+j])) {
//			return false
//		}
//	}
//
// and noticed that breaking the loop in the function would return true,
// which might be false, so returning 'maybe' is more fun and accurate
func isSamePattern(barcode, pattern string, barcodeIndex int) ImprovedBoolean {
	for j, color := range pattern {
		if barcodeIndex + j >= len(barcode) {
			return maybe
		}
		if !isSameColor(string(color), string(barcode[barcodeIndex+j])) {
			return no
		}
	}
	return yes
}

func isThisThePattern(barcode, pattern string) bool {
	for i := 0; i < len(barcode); i += len(pattern) {
		if isSamePattern(barcode, pattern, i) == no {
			return false
		}
	}

	leftoverLen := len(barcode) % len(pattern)
	if leftoverLen != 0 {
		newPattern := pattern[0:leftoverLen]
		skipIndexes := len(barcode) / len(pattern) * len(pattern)

		if isSamePattern(barcode, newPattern, skipIndexes) == no {
			return false
		}
	}

	return true
}

func allucinateInstructions(barcode string) int {
	instructionLength := 0
	if isSingleInstruction(barcode) {
		return 1
	}

	return instructionLength
}

func partOne(content []string) {
	totalInstructionLength := 0

	for _, barcode := range content {
		totalInstructionLength += allucinateInstructions(barcode)
	}

	fmt.Println(isThisThePattern("rgbrgbrg", "rgb") == true)
	fmt.Println(isThisThePattern("rgbrgbrg", "rg") == false)
	fmt.Println(isThisThePattern("rg?rg?rg", "rg") == false)
	fmt.Println(isThisThePattern("rg?rg?rg", "rgb") == true)
	fmt.Println(isThisThePattern("rg?rg?rg", "rgo") == true)
	fmt.Println(isThisThePattern("???", "r") == true)
	fmt.Println(isThisThePattern("?b?", "r") == false)
	fmt.Println(isThisThePattern("?b?", "b") == true)
	fmt.Println(isThisThePattern("b?gogyvg", "brgogyvg") == true)

	fmt.Println(totalInstructionLength)
}

func partTwo(content []string) {
	
}

func main() {
	content, err := getContent("example.txt")
	if err != nil {
		fmt.Println(err)
	}

	partOne(content)
	partTwo(content)
}
