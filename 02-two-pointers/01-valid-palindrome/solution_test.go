package validpalindrome

import "testing"

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{name: "sentence palindrome", s: "A man, a plan, a canal: Panama", want: true},
		{name: "not a palindrome", s: "race a car", want: false},
		{name: "only a space", s: " ", want: true},
		{name: "empty", s: "", want: true},
		{name: "only punctuation", s: ".,!?", want: true},
		{name: "single character", s: "x", want: true},
		{name: "mixed case", s: "Noon", want: true},
		{name: "digits", s: "12321", want: true},
		{name: "digit and letter differ", s: "0P", want: false},
		{name: "punctuation at both ends", s: ".,ab-a!", want: true},
		{name: "letters and digits", s: "a1b2B3a", want: false},
		{name: "even length", s: "abba", want: true},
		{name: "near palindrome", s: "abca", want: false},

		// Add your own cases here.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsPalindrome(tt.s)
			if got != tt.want {
				t.Errorf("IsPalindrome(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}
