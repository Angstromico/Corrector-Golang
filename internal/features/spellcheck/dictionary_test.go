package spellcheck

import (
	"strings"
	"testing"
)

func TestTrieDictionaryNormalizesAndKeepsHighestFrequency(t *testing.T) {
	data := "canción 42\ncancio\u0301n 51\nárbol 17\n"
	dictionary, err := NewTrieDictionaryFromReader(strings.NewReader(data))
	if err != nil {
		t.Fatalf("NewTrieDictionaryFromReader() error = %v", err)
	}

	if !dictionary.Contains("cancio\u0301n") || !dictionary.Contains("CANCIÓN") {
		t.Fatal("Contains() did not normalize decomposed Unicode and uppercase input")
	}
	if got := dictionary.Frequency("canción"); got != 51 {
		t.Errorf("Frequency(canción) = %d, want highest duplicate frequency 51", got)
	}
	if got := dictionary.Frequency("missing"); got != 0 {
		t.Errorf("Frequency(missing) = %d, want 0", got)
	}

	words := dictionary.Words()
	if len(words) != 2 || words[0] != "canción" || words[1] != "árbol" {
		t.Errorf("Words() = %v, want sorted normalized words", words)
	}
	words[0] = "changed"
	if !dictionary.Contains("canción") {
		t.Error("mutating Words() result changed the dictionary")
	}
}

func TestTrieDictionaryRejectsInvalidRows(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "missing frequency", data: "palabra\n"},
		{name: "invalid frequency", data: "palabra frecuente\n"},
		{name: "zero frequency", data: "palabra 0\n"},
		{name: "negative frequency", data: "palabra -1\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewTrieDictionaryFromReader(strings.NewReader(tt.data)); err == nil {
				t.Fatal("NewTrieDictionaryFromReader() expected an error")
			}
		})
	}
	if _, err := NewTrieDictionaryFromReader(nil); err == nil {
		t.Fatal("NewTrieDictionaryFromReader(nil) expected an error")
	}
}

func TestDefaultSpanishDictionaryCoverage(t *testing.T) {
	dictionary, err := NewDefaultDictionary()
	if err != nil {
		t.Fatalf("NewDefaultDictionary() error = %v", err)
	}
	if got := len(dictionary.Words()); got <= 50000 {
		t.Fatalf("default dictionary contains %d words, want more than 50,000", got)
	}
	for _, word := range []string{"árbol", "canción", "pingüino", "casa"} {
		if !dictionary.Contains(word) {
			t.Errorf("default dictionary does not contain %q", word)
		}
	}
	if dictionary.Frequency("EL") <= dictionary.Frequency("pingüino") {
		t.Error("expected common word el to have a higher frequency than pingüino")
	}
}

func BenchmarkTrieDictionaryContains(b *testing.B) {
	dictionary, err := NewDefaultDictionary()
	if err != nil {
		b.Fatalf("NewDefaultDictionary() error = %v", err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !dictionary.Contains("pingüino") {
			b.Fatal("expected pingüino in default dictionary")
		}
	}
}
