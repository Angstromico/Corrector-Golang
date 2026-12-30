package spellcheck

import "testing"

func TestDamerauLevenshteinEditOperations(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
		want int
	}{
		{name: "identical", a: "teclado", b: "teclado", want: 0},
		{name: "insertion", a: "ablar", b: "hablar", want: 1},
		{name: "deletion", a: "hablar", b: "ablar", want: 1},
		{name: "substitution", a: "caza", b: "casa", want: 1},
		{name: "accent and substitution", a: "arvol", b: "árbol", want: 2},
		{name: "adjacent transposition", a: "csa", b: "casa", want: 1},
		{name: "unrestricted transposition", a: "CA", b: "ABC", want: 2},
		{name: "unicode rune", a: "ano", b: "año", want: 1},
		{name: "canonical unicode", a: "cancio\u0301n", b: "canción", want: 0},
		{name: "empty source", a: "", b: "a", want: 1},
		{name: "empty strings", a: "", b: "", want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DamerauLevenshtein(tt.a, tt.b); got != tt.want {
				t.Errorf("DamerauLevenshtein(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
