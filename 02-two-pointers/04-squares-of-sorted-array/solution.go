package sortedsquares

import "math"

// SortedSquares returns the squares of the numbers in the sorted slice nums,
// sorted from smallest to largest.
func SortedSquares(nums []int) []int {
	squares := make([]int, len(nums))
	right := 0
	for ; right < len(nums); right++ {
		if nums[right] >= 0 {
			break
		}
	}

	left := right - 1
	i := 0
	for ; i < len(nums); i++ {
		if left < 0 || right >= len(nums) {
			break
		}
		if math.Abs(float64(nums[left])) <= math.Abs(float64(nums[right])) {
			squares[i] = nums[left] * nums[left]
			left--
		} else {
			squares[i] = nums[right] * nums[right]
			right++
		}
	}

	for right < len(nums) {
		squares[i] = nums[right] * nums[right]
		right++
		i++
	}

	for left >= 0 {
		squares[i] = nums[left] * nums[left]
		left--
		i++
	}

	return squares
}
