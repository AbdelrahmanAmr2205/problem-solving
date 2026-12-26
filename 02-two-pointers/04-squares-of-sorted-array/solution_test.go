package sortedsquares

import (
	"slices"
	"testing"
)

func TestSortedSquares(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{name: "negative and positive", nums: []int{-4, -1, 0, 3, 10}, want: []int{0, 1, 9, 16, 100}},
		{name: "equal squares", nums: []int{-7, -3, 2, 3, 11}, want: []int{4, 9, 9, 49, 121}},
		{name: "all positive", nums: []int{1, 2, 3}, want: []int{1, 4, 9}},
		{name: "all negative", nums: []int{-5, -3, -1}, want: []int{1, 9, 25}},
		{name: "single negative", nums: []int{-6}, want: []int{36}},
		{name: "single zero", nums: []int{0}, want: []int{0}},
		{name: "repeated values", nums: []int{-2, -2, 2, 2}, want: []int{4, 4, 4, 4}},
		{name: "largest square is on the left", nums: []int{-10, 1, 2}, want: []int{1, 4, 100}},

		// Add your own cases here.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := slices.Clone(tt.nums)
			got := SortedSquares(tt.nums)
			if !slices.Equal(got, tt.want) {
				t.Errorf("SortedSquares(%v) = %v, want %v", before, got, tt.want)
			}
		})
	}
}
