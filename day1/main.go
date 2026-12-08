package main

import (
	"fmt"
	"os"
	"sort"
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

type Pair struct {
	Key   int
	Value int
}

type PairList []Pair

func (p PairList) Len() int {
	return len(p)
}

func (p PairList) Less(i, j int) bool {
	return p[i].Value < p[j].Value
}

func (p PairList) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

func partOne(content []string) error {
	ids := map[int]int{}
	for _, rawId := range content {
		id, err := strconv.Atoi(rawId)
		if err != nil {
			return err
		}
		ids[id]++
	}
	pairs := make(PairList, len(ids))
	i := 0
	for k, v := range ids {
		pairs[i] = Pair{k, v}
		i++
	}
	// https://stackoverflow.com/a/18695740
	sort.Sort(sort.Reverse(pairs))

	result := pairs[0].Key * pairs[1].Key * pairs[2].Key
	fmt.Println(result)
	return nil
}

// Literally copy paste from partOne, but look for min instead of max
func partTwo(content []string) error {
	ids := map[int]int{}
	for _, rawId := range content {
		id, err := strconv.Atoi(rawId)
		if err != nil {
			return err
		}
		ids[id]++
	}
	pairs := make(PairList, len(ids))
	i := 0
	for k, v := range ids {
		pairs[i] = Pair{k, v}
		i++
	}
	// https://stackoverflow.com/a/18695740
	sort.Sort(pairs)

	result := pairs[0].Key * pairs[1].Key * pairs[2].Key
	fmt.Println(result)
	return nil
}

func main() {
	content, err := getContent("input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	if err := partOne(content); err != nil {
		fmt.Println(err)
		return
	}

	if err := partTwo(content); err != nil {
		fmt.Println(err)
		return
	}
}
