package validanagram

import "testing"

func TestIsAnagram(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
		want bool
	}{
		{name: "anagram", a: "listen", b: "silent", want: true},
		{name: "different letters", a: "hello", b: "world", want: false},
		{name: "same letters with different counts", a: "aab", b: "abb", want: false},
		{name: "second string is longer", a: "ab", b: "abb", want: false},
		{name: "first string is longer", a: "abb", b: "ab", want: false},
		{name: "both empty", a: "", b: "", want: true},
		{name: "one empty", a: "", b: "a", want: false},
		{name: "identical", a: "golang", b: "golang", want: true},
		{name: "case matters", a: "Go", b: "og", want: false},
		{name: "spaces count", a: "a b", b: "ab", want: false},
		{name: "unicode anagram", a: "日本", b: "本日", want: true},
		{name: "different unicode characters", a: "éĨ", b: "èĩ", want: false},

		// Add your own cases here.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsAnagram(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("IsAnagram(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
