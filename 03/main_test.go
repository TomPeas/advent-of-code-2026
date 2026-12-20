package main

import (
	"strings"
	"testing"
)

func TestCountSquaresInMap(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{strings.Join([]string{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		}, "\n"), 1},
		{strings.Join([]string{
			".#..#",
			".....",
			".....",
			".#..#",
			".....",
		}, "\n"), 1},
		{strings.Join([]string{
			".....",
			".....",
			".##..",
			".##..",
			".....",
		}, "\n"), 1},
		{strings.Join([]string{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		}, "\n"), 1},
		{strings.Join([]string{
			"#..#",
			".##.",
			".##.",
			"#..#",
		}, "\n"), 2},
		{strings.Join([]string{
			"#...#",
			".....",
			"..#.#",
			".....",
			"#.#.#",
		}, "\n"), 2},
		{strings.Join([]string{
			"#...#..",
			".......",
			"..#...#",
			".......",
			"#...#..",
			".......",
			"..#...#",
		}, "\n"), 2},
		{strings.Join([]string{
			".##..",
			".##.#",
			".....",
			"#.##.",
			"..##.",
		}, "\n"), 2},
		{strings.Join([]string{
			"#.#.#",
			".....",
			"#.#.#",
			".....",
			"#.#.#",
		}, "\n"), 5},
		{strings.Join([]string{
			"#####",
			"#####",
			"#####",
			"#####",
			"#####",
		}, "\n"), 30},
	}
	for _, tt := range tests {
		got := CountSquaresInMap(tt.input)
		if got != tt.want {
			t.Errorf("CountSquareInMap(%q) = %d; want %d", tt.input, got, tt.want)
		}
	}
}

func TestCountSquaresWithRotationInMap(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{
			"" +
				"#...#\n" +
				".....\n" +
				".....\n" +
				".....\n" +
				"#...#",
			1,
		},
		{
			"" +
				".#...\n" +
				"....#\n" +
				".....\n" +
				"#....\n" +
				"...#.",
			1,
		},
		{
			"" +
				"..#..\n" +
				".....\n" +
				"#...#\n" +
				".....\n" +
				"..#..",
			1,
		},
		{
			"" +
				"....#..\n" +
				".......\n" +
				"#......\n" +
				".......\n" +
				"......#\n" +
				".......\n" +
				"..#....",
			1,
		},
		{
			"" +
				"#..#..#\n" +
				".......\n" +
				".......\n" +
				"#..#..#\n" +
				".......\n" +
				".......\n" +
				"#..#..#",
			6,
		},
		{
			"" +
				"..#....\n" +
				"....#..\n" +
				".#....#\n" +
				"...#...\n" +
				"#....#.\n" +
				"..#....\n" +
				"....#..",
			6,
		},
		{
			"" +
				"#.###\n" +
				".##.#\n" +
				"##.##\n" +
				".#.#.\n" +
				".##.#",
			5,
		},
		{
			"" +
				"#######\n" +
				"#######\n" +
				"#######\n" +
				"#######\n" +
				"#######\n" +
				"#######\n" +
				"#######",
			196,
		},
	}
	for _, tt := range tests {
		got := CountSquaresWithRotationInMap(tt.input)
		if got != tt.want {
			t.Errorf("CountSquaresWithRotationInMap(%q) = %d; want %d", tt.input, got, tt.want)
		}
	}
}
