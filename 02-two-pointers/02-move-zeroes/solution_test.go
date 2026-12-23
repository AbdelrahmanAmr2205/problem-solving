package movezeroes

import (
	"slices"
	"testing"
)

func TestMoveZeroes(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{name: "zeros mixed in", nums: []int{0, 1, 0, 3, 12}, want: []int{1, 3, 12, 0, 0}},
		{name: "single zero", nums: []int{0}, want: []int{0}},
		{name: "single non-zero", nums: []int{5}, want: []int{5}},
		{name: "no zeros", nums: []int{1, 2, 3}, want: []int{1, 2, 3}},
		{name: "all zeros", nums: []int{0, 0, 0}, want: []int{0, 0, 0}},
		{name: "zeros already at the end", nums: []int{4, 2, 0, 0}, want: []int{4, 2, 0, 0}},
		{name: "zeros at the start", nums: []int{0, 0, 7, 8}, want: []int{7, 8, 0, 0}},
		{name: "negative numbers", nums: []int{-1, 0, -2, 0, 3}, want: []int{-1, -2, 3, 0, 0}},
		{name: "repeated values keep their order", nums: []int{2, 0, 1, 2, 0, 1}, want: []int{2, 1, 2, 1, 0, 0}},

		// Add your own cases here.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := slices.Clone(tt.nums)
			MoveZeroes(tt.nums)
			if !slices.Equal(tt.nums, tt.want) {
				t.Errorf("MoveZeroes(%v) changed it to %v, want %v", before, tt.nums, tt.want)
			}
		})
	}
}
