package spellcheck

import (
	"runtime"
	"strings"
	"testing"
)

func TestSuggesterPlanExamples(t *testing.T) {
	dictionary := newSuggesterTestDictionary(t, "casa 900\nhablar 800\nárbol 700\nteclado 600\nabcd 500\n")
	suggester, err := NewSuggester(dictionary, 2)
	if err != nil {
		t.Fatalf("NewSuggester() error = %v", err)
	}

	tests := []struct {
		word string
		want string
	}{
		{word: "caza", want: "casa"},
		{word: "ablar", want: "hablar"},
		{word: "arvol", want: "árbol"},
		{word: "abdc", want: "abcd"},
	}
	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			suggestions := suggester.Suggest(tt.word, 5)
			if len(suggestions) == 0 {
				t.Fatal("Suggest() returned no candidates")
			}
			if got := suggestions[0].Replacement; got != tt.want {
				t.Errorf("top suggestion = %q, want %q; all suggestions: %+v", got, tt.want, suggestions)
			}
			if suggestions[0].Confidence <= 0 {
				t.Errorf("suggestion confidence = %v, want positive confidence", suggestions[0].Confidence)
			}
		})
	}

	if got := suggester.Suggest("teclado", 5); len(got) != 0 {
		t.Errorf("Suggest(correct word) = %+v, want no suggestions", got)
	}
}

func TestSuggesterRanksByDistanceThenFrequency(t *testing.T) {
	dictionary := newSuggesterTestDictionary(t, "casa 50\ncaba 90\ncata 70\ncama 50\nbaba 1000\n")
	suggester, err := NewSuggester(dictionary, 2)
	if err != nil {
		t.Fatalf("NewSuggester() error = %v", err)
	}

	got := suggester.Suggest("caza", 4)
	want := []string{"caba", "cata", "cama", "casa"}
	if len(got) != len(want) {
		t.Fatalf("Suggest() returned %d results, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].Replacement != want[i] {
			t.Errorf("suggestion[%d] = %q, want %q", i, got[i].Replacement, want[i])
		}
	}
}

func TestSuggesterRespectsDistanceAndResultLimits(t *testing.T) {
	dictionary := newSuggesterTestDictionary(t, "casa 100\ncasas 50\n")
	suggester, err := NewSuggester(dictionary, 1)
	if err != nil {
		t.Fatalf("NewSuggester() error = %v", err)
	}

	if got := suggester.Suggest("zzzz", 5); len(got) != 0 {
		t.Errorf("Suggest() outside max distance = %+v, want no candidates", got)
	}
	if got := suggester.Suggest("caza", 0); len(got) != 0 {
		t.Errorf("Suggest() with zero result limit = %+v, want no candidates", got)
	}
	if got := suggester.Suggest("caza", 1); len(got) != 1 {
		t.Errorf("Suggest() with limit 1 returned %d candidates, want 1", len(got))
	}
}

func TestNewSuggesterRejectsInvalidConfiguration(t *testing.T) {
	dictionary := newSuggesterTestDictionary(t, "palabra 1\n")
	if _, err := NewSuggester(nil, 2); err == nil {
		t.Fatal("NewSuggester(nil, 2) expected an error")
	}
	for _, distance := range []int{-1, 3} {
		if _, err := NewSuggester(dictionary, distance); err == nil {
			t.Errorf("NewSuggester(dictionary, %d) expected an error", distance)
		}
	}
}

func TestDeleteVariantsContainUniqueSingleAndDoubleDeletions(t *testing.T) {
	var visit func([]rune)
	visit = func(prefix []rune) {
		word := string(prefix)
		want := bruteForceDeleteVariants(word)
		got := deleteVariants(word, 2)
		if len(got) != len(want) {
			t.Errorf("deleteVariants(%q) returned %d variants, want %d", word, len(got), len(want))
		}
		seen := make(map[string]struct{}, len(got))
		for _, variant := range got {
			if _, duplicate := seen[variant]; duplicate {
				t.Errorf("deleteVariants(%q) returned duplicate %q", word, variant)
			}
			seen[variant] = struct{}{}
			if _, ok := want[variant]; !ok {
				t.Errorf("deleteVariants(%q) returned unexpected variant %q", word, variant)
			}
		}
		if len(prefix) == 4 {
			return
		}
		for _, r := range []rune{'a', 'b', 'á'} {
			visit(append(prefix, r))
		}
	}
	visit(nil)
}

func newSuggesterTestDictionary(t *testing.T, data string) *TrieDictionary {
	t.Helper()
	dictionary, err := NewTrieDictionaryFromReader(strings.NewReader(data))
	if err != nil {
		t.Fatalf("NewTrieDictionaryFromReader() error = %v", err)
	}
	return dictionary
}

func bruteForceDeleteVariants(word string) map[string]struct{} {
	runes := []rune(word)
	variants := map[string]struct{}{word: {}}
	for i := range runes {
		variants[string(append(append([]rune(nil), runes[:i]...), runes[i+1:]...))] = struct{}{}
		for j := i + 1; j < len(runes); j++ {
			deleted := append([]rune(nil), runes[:i]...)
			deleted = append(deleted, runes[i+1:j]...)
			deleted = append(deleted, runes[j+1:]...)
			variants[string(deleted)] = struct{}{}
		}
	}
	return variants
}

func BenchmarkNewDefaultSuggester(b *testing.B) {
	dictionary, err := NewDefaultDictionary()
	if err != nil {
		b.Fatalf("NewDefaultDictionary() error = %v", err)
	}
	b.ResetTimer()
	var suggester *Suggester
	for i := 0; i < b.N; i++ {
		if suggester, err = NewSuggester(dictionary, 2); err != nil {
			b.Fatalf("NewSuggester() error = %v", err)
		}
	}
	runtime.GC()
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	b.ReportMetric(float64(memory.HeapAlloc)/(1024*1024), "heap-MB")
	runtime.KeepAlive(suggester)
}

func BenchmarkDefaultSuggesterSuggest(b *testing.B) {
	dictionary, err := NewDefaultDictionary()
	if err != nil {
		b.Fatalf("NewDefaultDictionary() error = %v", err)
	}
	suggester, err := NewSuggester(dictionary, 2)
	if err != nil {
		b.Fatalf("NewSuggester() error = %v", err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got := suggester.Suggest("arvol", 5); len(got) == 0 {
			b.Fatal("Suggest(arvol) returned no candidates")
		}
	}
}
