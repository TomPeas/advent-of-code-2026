package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/TomPeas/advent-of-code-2026/internal/input"
)

func parseInput(input string) ([]int, error) {
	lines := strings.Split(input, "\n")
	crates := make([]int, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err == nil {
			crates = append(crates, n)
		} else {
			return nil, err
		}
	}
	return crates, nil
}

func main() {
	rawInput, err := input.ReadInput()
	if err != nil {
		panic(err)
	}
	crates, err := parseInput(rawInput)
	if err != nil {
		panic(err)
	}
	sort.Ints(crates)
	var slices [][]int
	var start = 0
	var last = crates[0]
	for i := range crates {
		if crates[i] != last {
			slices = append(slices, crates[start:i])
			start = i
		}
		if i == len(crates)-1 {
			slices = append(slices, crates[start:i+1])
		}
		last = crates[i]
	}
	sort.Slice(slices, func(i, j int) bool {
		return len(slices[i]) > len(slices[j])
	})
	var result int = slices[0][0] * slices[1][0] * slices[2][0]
	fmt.Println("Part 1 Result:", result)
	end := slices[len(slices)-3:]
	fmt.Println("Part 2 Result:", end[0][0]*end[1][0]*end[2][0])
}
