package removeduplicates

// RemoveDuplicates moves the different values in the sorted slice nums to the
// front, in order, and returns how many there are.
func RemoveDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	left, right := 0, 1
	for ; right < len(nums); right++ {
		if nums[left] != nums[right] {
			left++
			nums[left], nums[right] = nums[right], nums[left]
		}
	}
	return left + 1
}
