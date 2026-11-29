package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	for _, size := range []int{-1, 0, 1, 100} {
		data := generateRandomElements(size)
		if size <= 0 {
			if len(data) != 0 {
				t.Errorf("size %d: got %d elements, want none", size, len(data))
			}
			continue
		}

		if len(data) != size {
			t.Errorf("size %d: got %d elements", size, len(data))
		}
		for _, value := range data {
			if value <= 0 {
				t.Errorf("size %d: got nonpositive value %d", size, value)
			}
		}
	}
}

func TestMaximum(t *testing.T) {
	cases := []struct {
		name string
		data []int
		want int
	}{
		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"single", []int{7}, 7},
		{"first", []int{9, 4, 1}, 9},
		{"last", []int{4, 1, 9}, 9},
		{"duplicates", []int{1, 9, 9, 2}, 9},
		{"negative", []int{-9, -2, -4}, -2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := maximum(tc.data); got != tc.want {
				t.Errorf("maximum(%v) = %d, want %d", tc.data, got, tc.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	cases := []struct {
		name string
		data []int
		want int
	}{
		{"empty", nil, 0},
		{"short", []int{4, 8, 2}, 8},
		{"one per chunk", []int{1, 3, 4, 8, 5, 2, 9, 7}, 9},
		{"remainder", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 20}, 20},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := maxChunks(tc.data); got != tc.want {
				t.Errorf("maxChunks(%v) = %d, want %d", tc.data, got, tc.want)
			}
		})
	}
}
