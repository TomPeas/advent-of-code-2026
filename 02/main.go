package main

import (
	"fmt"
	"slices"

	"github.com/TomPeas/advent-of-code-2026/internal/input"
)

func printMatrix(matrix map[rune]map[rune]int, rows, columns []rune) {
	fmt.Printf("%6s", "")
	for _, column := range columns {
		fmt.Printf("%6c", column)
	}
	fmt.Println()

	for _, row := range rows {
		fmt.Printf("%6c", row)
		for _, column := range columns {
			if value, ok := matrix[row][column]; ok {
				fmt.Printf("%6d", value)
			} else {
				fmt.Printf("%6s", "-")
			}
		}
		fmt.Println()
	}
}

func createWaypointMatrix(alphabet []rune) map[rune]map[rune]int {
	matrix := make(map[rune]map[rune]int)
	for i, from := range alphabet {
		reordered := make([]rune, 0, len(alphabet))
		reordered = append(reordered, alphabet[i:]...)
		reordered = append(reordered, alphabet[:i]...)
		distancesMap := make(map[rune]int)
		for j, to := range reordered {
			if from == to {
				distancesMap[to] = len(alphabet)
			} else {
				distancesMap[to] = j
			}
		}
		matrix[from] = distancesMap
	}
	//printMatrix(matrix, alphabet, alphabet)
	return matrix
}

func parseInput(rawInput string) []rune {
	return []rune(rawInput)
}

func totalDistance(rawInput string) int {
	var alphabet = []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	matrix := createWaypointMatrix(alphabet)
	instructions := parseInput(rawInput)
	var totalDistance int
	var currentWaypoint rune = alphabet[0]
	for _, instruction := range instructions {
		totalDistance += matrix[currentWaypoint][instruction]
		currentWaypoint = instruction
	}
	return totalDistance
}

func rearrangedTotalDistance(rawInput string) int {
	var alphabet = []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	matrix := createWaypointMatrix(alphabet)
	instructions := parseInput(rawInput)
	instructionsRemaining := slices.Clone(instructions)
	rearranged := make([]rune, 0, len(instructions))
	for i, _ := range instructions {
		if i == 0 {
			index := slices.Index(instructionsRemaining, 'r')
			rearranged = append(rearranged, 'r')
			slices.Delete(instructionsRemaining, index, index+1)
		}
		var currentWaypoint rune = rearranged[len(rearranged)-1]
		type NewWaypoint struct {
			waypoint rune
			distance int
			pos      int
		}
		var newWaypoint NewWaypoint
		for pos, waypoint := range instructionsRemaining {
			distance := matrix[currentWaypoint][waypoint]
			if distance > newWaypoint.distance {
				newWaypoint = NewWaypoint{
					waypoint: waypoint,
					distance: distance,
					pos:      pos,
				}
			}
		}
		rearranged = append(rearranged, newWaypoint.waypoint)
		slices.Delete(instructionsRemaining, newWaypoint.pos, newWaypoint.pos+1)
	}
	dist := totalDistance(string(rearranged))
	return dist
}

func main() {
	rawInput, err := input.ReadInput()
	if err != nil {
		panic(err)
	}
	fmt.Println("Part 1 Result:", totalDistance(rawInput))
	fmt.Println("Part 2 Result:", rearrangedTotalDistance(rawInput))
}
