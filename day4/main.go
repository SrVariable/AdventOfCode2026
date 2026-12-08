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

func isSameColor(c1, c2 string) bool {
	return c1 == c2 || c2 == "?" || c1 == "?"
}

func isThisThePattern(pattern, barcode string) bool {
	for i := range len(barcode) {
		pIndex := i % len(pattern)
		if !isSameColor(string(pattern[pIndex]), string(barcode[i])) {
			return false
		}
		// NOTE(srvariable): Without this, the following barcode:
		//
		// "??bg??g"
		//
		// returns 2 instructions instead of 3, because these 'b' and 'g'
		//
		// "??bg??g"
		//    ^   ^
		// compares to '?' which would result in the same color, despite 'b' != 'g'
		if string(pattern[pIndex]) == "?" {
			newPattern := []byte(pattern)
			newPattern[pIndex] = barcode[i]
			pattern = string(newPattern)
		}
	}
	return true
}

func getInstructionLength(barcode string) int {
	colors := map[string]int{}
	for _, c := range barcode {
		colors[string(c)]++
	}
	nColors := len(colors)
	if nColors < 2 {
		return 1
	}
	if colors["?"] > 0 {
		nColors--
	}

	for i := nColors; i < len(barcode); i++ {
		chunk := barcode[:i]
		if isThisThePattern(chunk, barcode) {
			//fmt.Println(barcode, chunk, len(chunk))
			return len(chunk)
		}
	}
	return len(barcode)
}

func partOne(content []string) {
	totalInstructionLength := 0

	for _, barcode := range content {
		totalInstructionLength += getInstructionLength(barcode)
	}

	fmt.Println(totalInstructionLength)
}

func partTwo(content []string) {
	var barcode strings.Builder
	for _, line := range content {
		barcode.WriteString(strings.Trim(line, "\n"))
	}
	fmt.Println(barcode.String())
	totalInstructionLength := getInstructionLength(barcode.String())

	fmt.Println(totalInstructionLength)
}

func main() {
	content, err := getContent("input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	partOne(content)
	partTwo(content)

	//fmt.Println(getInstructionLength("???"))
	//fmt.Println(getInstructionLength("???v"))
	//fmt.Println(getInstructionLength("?r?vrg"))
	//fmt.Println(getInstructionLength("h?l?o"))
	//fmt.Println(getInstructionLength("rbgy???b"))
	//fmt.Println(getInstructionLength("rbgyb"))
	//fmt.Println(getInstructionLength("rgbrgbrgbrg"))
	//fmt.Println(getInstructionLength("o??b????"))
	//fmt.Println(getInstructionLength("?r???v??"))
	//fmt.Println((getInstructionLength("??bg??g") == 3) == true)
}
