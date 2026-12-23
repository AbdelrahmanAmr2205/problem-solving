package validpalindrome

// IsPalindrome reports whether s reads the same forwards and backwards,
// ignoring case and any character that isn't a letter or a digit.
func IsPalindrome(s string) bool {
	left, right := 0, len(s)-1
	var flag bool
	for left < right {
		flag = false
		leftVal, rightVal := lower(rune(s[left])), lower(rune(s[right]))
		if !isAlphanumeric(leftVal) {
			left++
			flag = true
		}
		if !isAlphanumeric(rightVal) {
			right--
			flag = true
		}
		if flag {
			continue
		}
		if leftVal != rightVal {
			return false
		}
		left++
		right--
	}

	return true
}

func isAlphanumeric(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9')
}

func lower(r rune) rune {
	if r >= 'A' && r <= 'Z' {
		return r + 32
	}
	return r
}
