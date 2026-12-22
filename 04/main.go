package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/TomPeas/advent-of-code-2026/internal/input"
)

var (
	colours = []rune{'r', 'g', 'b', 'o', 'v', 'y'}
)

func fitPattern(barcodeSegment, pattern []rune) bool {
	for i, char := range barcodeSegment {
		if pattern[i] == '?' {
			continue
		}
		if char == '?' {
			continue
		}
		if char != pattern[i] {
			return false
		}
	}
	return true
}

func checkPattern(barcode, pattern []rune) bool {
	for i := 0; i < len(barcode); i += len(pattern) {
		end := min(i+len(pattern), len(barcode))
		segment := barcode[i:end]
		if !fitPattern(segment, pattern) {
			return false
		}
		if len(segment) == len(pattern) {
			for i, char := range pattern {
				if char == '?' {
					if segment[i] != '?' {
						pattern[i] = segment[i]
					}
				}
			}
		}
	}
	return true
}

func parseBarcode(rawInput string) []rune {
	return []rune(rawInput)
}

func minimumBarcodePattern(barcode []rune) []rune {
	for i := range barcode {
		patternToCheck := barcode[:i+1]
		if checkPattern(barcode, slices.Clone(patternToCheck)) {
			return patternToCheck
		}
	}
	return barcode
}

func minimumInstructions(barcodes [][]rune) int {
	res := 0
	for _, barcode := range barcodes {
		minimumPattern := minimumBarcodePattern(barcode)
		res += len(minimumPattern)
	}
	return res
}

func minimumInstructionsPart2(barcodes [][]rune) int {
	barcode := slices.Concat(barcodes...)
	minimumPattern := minimumBarcodePattern(barcode)
	return len(minimumPattern)
}

func main() {
	rawInput, err := input.ReadInput()
	var barcodes [][]rune
	for line := range strings.SplitSeq(rawInput, "\n") {
		barcodes = append(barcodes, parseBarcode(line))
	}
	if err != nil {
		panic(err)
	}

	fmt.Println("Part 1 Result: ", minimumInstructions(barcodes))
	fmt.Println("Part 2 Result: ", minimumInstructionsPart2(barcodes))
}
