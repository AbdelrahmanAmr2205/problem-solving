package isomorphicstrings

// IsIsomorphic reports whether t can be made by consistently replacing the
// characters in s, with no two characters in s replaced by the same character.
func IsIsomorphic(s, t string) bool {
	if len(s) != len(t) {
		return false
	}
	replacement := make(map[byte]byte)
	used := make(map[byte]struct{})

	for i := range s {
		x, ok := replacement[s[i]]
		if !ok {
			_, exists := used[t[i]]
			if exists {
				return false
			}
			replacement[s[i]] = t[i]
			used[t[i]] = struct{}{}
		} else if x != t[i] {
			return false
		}
	}

	return true
}
