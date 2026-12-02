package firstuniquecharacter

// FirstUniqChar returns the index of the first character that appears exactly
// once in s, or -1 if there is no such character.
func FirstUniqChar(s string) int {
	freq := make([]int, 26)

	for _, c := range s {
		freq[c-97]++
	}

	for i, c := range s {
		if freq[c-97] == 1 {
			return i
		}
	}

	return -1
}
