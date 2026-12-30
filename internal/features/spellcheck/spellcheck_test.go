package spellcheck

import (
	"strings"
	"testing"

	"corrector-ortografico/internal/core/diagnostic"
	"corrector-ortografico/internal/core/token"
	"corrector-ortografico/internal/features/parser"
)

func TestSpellcheckerCheckTokenPreservesCaseAndAccents(t *testing.T) {
	checker, err := NewSpellchecker(newSuggesterTestDictionary(t, "árbol 100\n"))
	if err != nil {
		t.Fatalf("NewSpellchecker() error = %v", err)
	}

	tests := []struct {
		name        string
		word        string
		replacement string
	}{
		{name: "lowercase", word: "arvol", replacement: "árbol"},
		{name: "title case", word: "Arvol", replacement: "Árbol"},
		{name: "uppercase", word: "ARVOL", replacement: "ÁRBOL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			span := token.Span{Start: 4, End: 9, Line: 2, Column: 3}
			result := checker.CheckToken(token.NewToken(token.TokenWord, tt.word, span))
			if result == nil {
				t.Fatal("CheckToken() returned no diagnostic")
			}
			if result.RuleID != spellcheckRuleID || result.Severity != diagnostic.SeverityError {
				t.Errorf("diagnostic rule/severity = %q/%v", result.RuleID, result.Severity)
			}
			if result.Span != span {
				t.Errorf("diagnostic span = %+v, want %+v", result.Span, span)
			}
			if len(result.Suggestions) == 0 || result.Suggestions[0].Replacement != tt.replacement {
				t.Errorf("suggestions = %+v, want top replacement %q", result.Suggestions, tt.replacement)
			}
		})
	}
}

func TestSpellcheckerCheckTokenIgnoresCorrectAndNonWordTokens(t *testing.T) {
	checker, err := NewSpellchecker(newSuggesterTestDictionary(t, "árbol 100\n"))
	if err != nil {
		t.Fatalf("NewSpellchecker() error = %v", err)
	}

	tests := []*token.Token{
		token.NewToken(token.TokenWord, "árbol", token.Span{}),
		token.NewToken(token.TokenNumber, "2026", token.Span{}),
		token.NewToken(token.TokenPunctuation, ".", token.Span{}),
		token.NewToken(token.TokenWord, "https://ejemplo.com/arvol", token.Span{}),
		token.NewToken(token.TokenWord, "ejemplo.com", token.Span{}),
		nil,
	}
	for _, tok := range tests {
		if got := checker.CheckToken(tok); got != nil {
			t.Errorf("CheckToken(%v) = %+v, want nil", tok, got)
		}
	}
	if got := checker.CheckToken(token.NewToken(token.TokenWord, "inventadísima", token.Span{})); got == nil {
		t.Error("CheckToken(unknown word without candidates) returned nil")
	} else if got.Suggestions == nil || len(got.Suggestions) != 0 {
		t.Errorf("unknown word without candidates has suggestions %+v, want an empty slice", got.Suggestions)
	}
}

func TestSpellcheckerCheckDocumentSkipsNumbersAndURLs(t *testing.T) {
	text := "Arvol 2026 https://ejemplo.com/caza www.ejemplo.com/arvol. ejemplo.com caza"
	lexer := parser.NewLexer(text)
	tokens, err := lexer.Tokenize()
	if err != nil {
		t.Fatalf("Tokenize() error = %v", err)
	}
	document, err := parser.NewASTBuilder().Build(tokens)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	dictionary := newSuggesterTestDictionary(t, "árbol 100\ncasa 90\n")
	checker, err := NewSpellchecker(dictionary)
	if err != nil {
		t.Fatalf("NewSpellchecker() error = %v", err)
	}

	got := checker.Check(document)
	if len(got) != 2 {
		t.Fatalf("Check() returned %d diagnostics, want 2: %+v", len(got), got)
	}
	wantWords := []string{"Arvol", "caza"}
	wantStarts := []int{strings.Index(text, "Arvol"), strings.LastIndex(text, "caza")}
	for i, diagnostic := range got {
		if diagnostic.Span.Start != wantStarts[i] || diagnostic.Span.End != wantStarts[i]+len(wantWords[i]) {
			t.Errorf("diagnostic[%d] span = %+v, want start %d and length %d",
				i, diagnostic.Span, wantStarts[i], len(wantWords[i]))
		}
		if !strings.Contains(diagnostic.Message, wantWords[i]) {
			t.Errorf("diagnostic[%d] message = %q, want it to mention %q", i, diagnostic.Message, wantWords[i])
		}
	}
	if got[0].Suggestions[0].Replacement != "Árbol" {
		t.Errorf("title-case suggestion = %q, want Árbol", got[0].Suggestions[0].Replacement)
	}
	if got[1].Suggestions[0].Replacement != "casa" {
		t.Errorf("lowercase suggestion = %q, want casa", got[1].Suggestions[0].Replacement)
	}
}

func TestSpellcheckerCheckHandlesNilDocumentAndInvalidConstructor(t *testing.T) {
	if _, err := NewSpellchecker(nil); err == nil {
		t.Fatal("NewSpellchecker(nil) expected an error")
	}
	checker, err := NewSpellchecker(newSuggesterTestDictionary(t, "palabra 1\n"))
	if err != nil {
		t.Fatalf("NewSpellchecker() error = %v", err)
	}
	if got := checker.Check(nil); len(got) != 0 {
		t.Errorf("Check(nil) = %+v, want no diagnostics", got)
	}
}
