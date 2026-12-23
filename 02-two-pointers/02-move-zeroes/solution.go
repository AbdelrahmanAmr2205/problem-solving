package movezeroes

// MoveZeroes moves every zero in nums to the end, in place, keeping the other
// numbers in their original order.
func MoveZeroes(nums []int) {
	left := 0
	for ; left < len(nums)-1; left++ {
		if nums[left] == 0 {
			break
		}
	}
	right := left + 1
	for right < len(nums) {
		if nums[right] == 0 {
			right++
		} else {
			nums[left], nums[right] = nums[right], nums[left]
			left++
			right++
		}
	}
}
