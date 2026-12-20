package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/TomPeas/advent-of-code-2026/internal/input"
)

type coords struct {
	x int
	y int
}

type side struct {
	length int
	a      coords
	b      coords
}

func parseInput(input string) []coords {
	coordsMap := []coords{}
	for y, line := range strings.Split(input, "\n") {
		for x, char := range line {
			if char == '#' {
				coordsMap = append(coordsMap, coords{x: x, y: y})
			}
		}
	}
	return coordsMap
}

func computeSideLength(coordA, coordB coords) int {
	if coordA.x == coordB.x {
		return coordB.y - coordA.y
	}
	if coordA.y == coordB.y {
		return coordB.x - coordA.x
	}
	dx := coordB.x - coordA.x
	dy := coordB.y - coordA.y
	return int(math.Sqrt(float64(dx*dx + dy*dy)))
}

func computeParallelCorner(treeCoord coords, length int) coords {
	return coords{x: treeCoord.x, y: treeCoord.y + length}
}

func computeRotatedCorner(side side) []coords {
	return []coords{
		{x: side.a.x + (side.b.y - side.a.y), y: side.a.y - (side.b.x - side.a.x)},
		{x: side.b.x - (side.a.y - side.b.y), y: side.b.y + (side.a.x - side.b.x)},
	}
}

func CountSquaresInMap(input string) int {
	treeCoords := parseInput(input)
	var squares int = 0
	for i, coord := range treeCoords {
		for _, other := range treeCoords[i+1:] {
			if other.y != coord.y {
				break
			}
			length := computeSideLength(coord, other)
			parallelCornerA := slices.Index(treeCoords, computeParallelCorner(coord, length))
			parallelCornerB := slices.Index(treeCoords, computeParallelCorner(other, length))
			if parallelCornerA != -1 && parallelCornerB != -1 {
				squares++
			}

		}
	}
	return squares
}

func CountSquaresWithRotationInMap(input string) int {
	treeCoords := parseInput(input)
	var squares [][]coords = [][]coords{}
	for i, coord := range treeCoords {
		for _, other := range treeCoords[i+1:] {
			length := computeSideLength(coord, other)
			topSide := side{length: length, a: coord, b: other}
			rotatedCorners := computeRotatedCorner(topSide)
			parallelCornerA := slices.Index(treeCoords, rotatedCorners[0])
			parallelCornerB := slices.Index(treeCoords, rotatedCorners[1])
			if parallelCornerA != -1 && parallelCornerB != -1 {
				squareCoords := []coords{coord, other, rotatedCorners[0], rotatedCorners[1]}
				slices.SortFunc(squareCoords, func(a, b coords) int {
					return cmp.Compare(a.x, b.x)
				})
				if slices.Index(squares, squareCoords) != -1 {
					continue
				}
				fmt.Println("Square: ", squareCoords)
				squares = append(squares, squareCoords)
			}
		}
	}
	return len(squares)
}

func main() {
	rawInput, err := input.ReadInput()
	if err != nil {
		panic(err)
	}

	fmt.Println("Part 1 Result: ", CountSquaresInMap(rawInput))
	fmt.Println("Part 2 Result: ", CountSquaresWithRotationInMap(rawInput))
}
