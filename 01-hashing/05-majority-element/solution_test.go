package majorityelement

import "testing"

func TestMajorityElement(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{name: "short", nums: []int{3, 2, 3}, want: 3},
		{name: "longer", nums: []int{2, 2, 1, 1, 1, 2, 2}, want: 2},
		{name: "single element", nums: []int{7}, want: 7},
		{name: "all the same", nums: []int{4, 4, 4, 4}, want: 4},
		{name: "majority at the end", nums: []int{1, 2, 3, 9, 9, 9, 9}, want: 9},
		{name: "majority at the start", nums: []int{5, 5, 5, 1, 2}, want: 5},
		{name: "negative numbers", nums: []int{-1, -1, 2, -1}, want: -1},
		{name: "zeros", nums: []int{0, 8, 0}, want: 0},
		{name: "spread out", nums: []int{6, 1, 6, 2, 6, 3, 6}, want: 6},

		// Add your own cases here.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MajorityElement(tt.nums)
			if got != tt.want {
				t.Errorf("MajorityElement(%v) = %d, want %d", tt.nums, got, tt.want)
			}
		})
	}
}
