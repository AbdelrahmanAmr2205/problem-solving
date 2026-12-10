package majorityelement

// MajorityElement returns the value that appears more than len(nums)/2 times.
func MajorityElement(nums []int) int {
	threshold := len(nums) / 2
	freq := make(map[int]int)
	var ans int

	for _, num := range nums {
		freq[num]++
	}

	for num, f := range freq {
		if f > threshold {
			ans = num
			break
		}
	}

	return ans
}
