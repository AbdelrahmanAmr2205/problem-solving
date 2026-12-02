package validanagram

import "unicode/utf8"

// IsAnagram reports whether t is a rearrangement of the characters in s.
func IsAnagram(s, t string) bool {
	if len(s) != len(t) || utf8.RuneCountInString(s) != utf8.RuneCountInString(t) {
		return false
	}

	freq := make(map[rune]int)
	for _, c := range s {
		freq[c]++
	}

	count := len(freq)

	for _, c := range t {
		freq[c]--
	}

	if count != len(freq) {
		return false
	}

	for _, f := range freq {
		if f != 0 {
			return false
		}
	}

	return true
}
