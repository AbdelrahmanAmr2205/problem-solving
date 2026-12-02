package firstuniquecharacter

import "testing"

func TestFirstUniqChar(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{name: "unique after a repeated character", s: "golang", want: 1},
		{name: "unique between repeated characters", s: "swiss", want: 1},
		{name: "no unique character", s: "abab", want: -1},
		{name: "empty", s: "", want: -1},
		{name: "single character", s: "z", want: 0},
		{name: "all unique", s: "abc", want: 0},
		{name: "unique at the end", s: "aabbc", want: 4},
		{name: "odd number of repeats", s: "aaab", want: 3},

		// Add your own cases here.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FirstUniqChar(tt.s)
			if got != tt.want {
				t.Errorf("FirstUniqChar(%q) = %d, want %d", tt.s, got, tt.want)
			}
		})
	}
}
