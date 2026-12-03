package twosum

// TwoSum returns the indices of the two numbers in nums that add up to target.
func TwoSum(nums []int, target int) []int {
	need := make(map[int]int)
	for i, n := range nums {
		j, ok := need[n]
		if ok {
			return []int{i, j}
		}
		need[target-n] = i
	}

	return nil
}
