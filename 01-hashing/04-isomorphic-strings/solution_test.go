package isomorphicstrings

import "testing"

func TestIsIsomorphic(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
		want bool
	}{
		{name: "isomorphic", a: "egg", b: "add", want: true},
		{name: "one character needs two replacements", a: "foo", b: "bar", want: false},
		{name: "longer isomorphic strings", a: "paper", b: "title", want: true},
		{name: "two characters need the same replacement", a: "badc", b: "baba", want: false},
		{name: "different characters become the same", a: "ab", b: "aa", want: false},
		{name: "same characters become different", a: "aa", b: "ab", want: false},
		{name: "characters swap", a: "ab", b: "ba", want: true},
		{name: "identical", a: "hello", b: "hello", want: true},
		{name: "single character", a: "a", b: "z", want: true},
		{name: "both empty", a: "", b: "", want: true},
		{name: "digits and symbols", a: "13!1", b: "42?4", want: true},

		// Add your own cases here.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsIsomorphic(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("IsIsomorphic(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
