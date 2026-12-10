package main

import "testing"

func TestTotalDistance(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
		{"rvvvbg", 33},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			got := totalDistance(tt.program)
			if got != tt.want {
				t.Errorf("run(%q) = %d; want %d", tt.program, got, tt.want)
			}
		})
	}
}

func TestRearrangedTotalDistance(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}
	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			got := rearrangedTotalDistance(tt.program)
			if got != tt.want {
				t.Errorf("rearrangedTotalDistance(%q) = %d; want %d", tt.program, got, tt.want)
			}
		})
	}
}
