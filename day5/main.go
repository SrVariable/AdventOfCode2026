package main

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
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

func isMatch(pattern, instruction string) bool {
	if v, err := regexp.MatchString(pattern, instruction); err != nil {
		fmt.Println(err)
		os.Exit(1)
		return false
	} else {
		return v
	}
}

func Atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return n
}

func appendValue(value string, initialValue int) int {
	if initialValue == 0 {
		return Atoi(value)
	}
	return Atoi(fmt.Sprintf("%d%s", initialValue, value))
}

func multiplyValue(value string, initialValue int) int {
	return initialValue * Atoi(value)
}

func divideValue(value string, initialValue int) int {
	v := Atoi(value)
	if v == 0 {
		return 0
	}
	return initialValue / v
}

func replaceValue(from, to string, initialValue int) int {
	return Atoi(strings.ReplaceAll(strconv.Itoa(initialValue), from, to))
}

func valueToOctal(initialValue int) int {
	return Atoi(strconv.FormatInt(int64(initialValue), 8))
}

func removeLastDigit(initialValue int) int {
	s := strconv.FormatInt(int64(initialValue), 10)
	if len(s) == 1 {
		return 0
	}
	return Atoi(s[:len(s)-1])
}

func decodeInstruction(instruction string, initialValue int) int {
	strippedInstruction := instruction[1 : len(instruction)-1]
	if isMatch(`^\d+$`, strippedInstruction) {
		return appendValue(strippedInstruction, initialValue)
	} else if isMatch(`^\*\d+$`, strippedInstruction) {
		return multiplyValue(strippedInstruction[1:], initialValue)
	} else if isMatch(`^/\d+$`, strippedInstruction) {
		return divideValue(strippedInstruction[1:], initialValue)
	} else if isMatch(`^\d+->\d+$`, strippedInstruction) {
		i := strings.Index(strippedInstruction, "-")
		return replaceValue(strippedInstruction[:i], strippedInstruction[i+2:], initialValue)
	} else if strippedInstruction == "oct" {
		return valueToOctal(initialValue)
	} else if strippedInstruction == "bksp" {
		return removeLastDigit(initialValue)
	}

	return 0
}

func partOne(content []string) {
	instructions := strings.Split(content[0], " ")
	var values []int
	for i := range instructions {
		value := decodeInstruction(instructions[i], 0)
		if !slices.Contains(values, value) {
			values = append(values, value)
		}
	}

	for range 2 {
		var values2 []int
		for i := range instructions {
			for j := range values {
				if values[j] == 0 {
					continue
				}
				value := decodeInstruction(instructions[i], values[j])
				if !slices.Contains(values2, value) {
					values2 = append(values2, value)
				}
			}
		}
		for i := range values2 {
			if !slices.Contains(values, values2[i]) {
				values = append(values, values2[i])
			}
		}
	}

	sum := 0
	for i := range values {
		sum += values[i]
	}
	fmt.Println(sum)
}

func partTwo(content []string) {
	instructions := strings.Split(content[0], " ")
	var values []int
	for i := range instructions {
		value := decodeInstruction(instructions[i], 0)
		if !slices.Contains(values, value) {
			values = append(values, value)
		}
	}

	for {
		prevLen := len(values)
		for i := range instructions {
			for j := range values {
				if values[j] == 0 {
					continue
				}
				value := decodeInstruction(instructions[i], values[j])
				if !slices.Contains(values, value) && value < 10000 {
					values = append(values, value)
				}
			}
		}
		if prevLen == len(values) {
			break
		}
	}

	sum := 0
	for i := range values {
		sum += values[i]
	}
	fmt.Println(sum)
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
