package removeduplicates

import (
	"slices"
	"testing"
)

func TestRemoveDuplicates(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int // the first k elements after the call
	}{
		{name: "one duplicate", nums: []int{1, 1, 2}, want: []int{1, 2}},
		{name: "several duplicates", nums: []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}, want: []int{0, 1, 2, 3, 4}},
		{name: "empty", nums: []int{}, want: []int{}},
		{name: "single element", nums: []int{7}, want: []int{7}},
		{name: "no duplicates", nums: []int{1, 2, 3}, want: []int{1, 2, 3}},
		{name: "all the same", nums: []int{5, 5, 5, 5}, want: []int{5}},
		{name: "duplicates at the end", nums: []int{1, 2, 3, 3, 3}, want: []int{1, 2, 3}},
		{name: "negative numbers", nums: []int{-3, -3, -1, 0, 0, 2}, want: []int{-3, -1, 0, 2}},

		// Add your own cases here.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := slices.Clone(tt.nums)
			k := RemoveDuplicates(tt.nums)
			if k != len(tt.want) {
				t.Fatalf("RemoveDuplicates(%v) = %d, want %d", before, k, len(tt.want))
			}
			if got := tt.nums[:k]; !slices.Equal(got, tt.want) {
				t.Errorf("RemoveDuplicates(%v): first %d elements are %v, want %v", before, k, got, tt.want)
			}
		})
	}
}
