package twosum

import "testing"

func TestTwoSum(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
	}{
		{name: "first two numbers", nums: []int{2, 7, 11, 15}, target: 9},
		{name: "first number can't be used twice", nums: []int{3, 2, 4}, target: 6},
		{name: "duplicate values", nums: []int{3, 3}, target: 6},
		{name: "negative numbers", nums: []int{-3, 4, 3, 90}, target: 0},
		{name: "zeros", nums: []int{0, 4, 3, 0}, target: 0},
		{name: "negative target", nums: []int{-1, -2, -3, -4, -5}, target: -8},
		{name: "answer at the end", nums: []int{1, 2, 3, 4, 5, 6}, target: 11},

		// Add your own cases here.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TwoSum(tt.nums, tt.target)

			// More than one answer can be correct, for example [0, 1] or [1, 0],
			// so check that the result is valid instead of comparing exact values.
			if len(got) != 2 {
				t.Fatalf("TwoSum(%v, %d) = %v, want 2 indices", tt.nums, tt.target, got)
			}
			i, j := got[0], got[1]
			if i < 0 || i >= len(tt.nums) || j < 0 || j >= len(tt.nums) {
				t.Fatalf("TwoSum(%v, %d) = %v, index out of range", tt.nums, tt.target, got)
			}
			if i == j {
				t.Fatalf("TwoSum(%v, %d) = %v, used the same index twice", tt.nums, tt.target, got)
			}
			if sum := tt.nums[i] + tt.nums[j]; sum != tt.target {
				t.Errorf("TwoSum(%v, %d) = %v, numbers add up to %d", tt.nums, tt.target, got, sum)
			}
		})
	}
}
