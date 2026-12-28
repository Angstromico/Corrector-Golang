package parser_test

import (
	"testing"

	"corrector-ortografico/internal/core/token"
	"corrector-ortografico/internal/features/parser"
)

func TestLexerSpanishInvertedPunctuation(t *testing.T) {
	text := "¿Cómo estás hoy? ¡Muy bien!"
	lexer := parser.NewLexer(text)
	tokens, err := lexer.Tokenize()
	if err != nil {
		t.Fatalf("Tokenize() error = %v", err)
	}

	var values []string
	for _, tok := range tokens {
		if tok.Type != token.TokenWhitespace {
			values = append(values, tok.Value)
		}
	}

	want := []string{"¿", "Cómo", "estás", "hoy", "?", "¡", "Muy", "bien", "!"}
	if len(values) != len(want) {
		t.Fatalf("token values = %v, want %v", values, want)
	}
	for i := range want {
		if values[i] != want[i] {
			t.Errorf("token[%d].Value = %q, want %q", i, values[i], want[i])
		}
	}
}

func TestLexerAccentsNAndHyphenatedWords(t *testing.T) {
	text := "Árbol niño teórico-práctico español Ñandú"
	tokens, err := parser.NewLexer(text).Tokenize()
	if err != nil {
		t.Fatalf("Tokenize() error = %v", err)
	}

	var words []string
	for _, tok := range tokens {
		if tok.Type == token.TokenWord {
			words = append(words, tok.Value)
		}
	}

	want := []string{"Árbol", "niño", "teórico-práctico", "español", "Ñandú"}
	if len(words) != len(want) {
		t.Fatalf("word values = %v, want %v", words, want)
	}
	for i := range want {
		if words[i] != want[i] {
			t.Errorf("word[%d] = %q, want %q", i, words[i], want[i])
		}
	}
}

func TestLexerAbbreviations(t *testing.T) {
	text := "Dr. Pérez vive en Madrid, ej. Toledo, y usa etc."
	tokens, err := parser.NewLexer(text).Tokenize()
	if err != nil {
		t.Fatalf("Tokenize() error = %v", err)
	}

	var words []string
	for _, tok := range tokens {
		if tok.Type == token.TokenWord {
			words = append(words, tok.Value)
		}
	}

	want := []string{"Dr.", "Pérez", "vive", "en", "Madrid", "ej.", "Toledo", "y", "usa", "etc."}
	if len(words) != len(want) {
		t.Fatalf("word values = %v, want %v", words, want)
	}
	for i := range want {
		if words[i] != want[i] {
			t.Errorf("word[%d] = %q, want %q", i, words[i], want[i])
		}
	}
}

func TestLexerExactRuneOffsetsAndSubstring(t *testing.T) {
	text := "¡Niño está aquí!"
	tokens, err := parser.NewLexer(text).Tokenize()
	if err != nil {
		t.Fatalf("Tokenize() error = %v", err)
	}

	runes := []rune(text)
	for _, tok := range tokens {
		if tok.Span.Start < 0 || tok.Span.End > len(runes) || tok.Span.Start > tok.Span.End {
			t.Fatalf("invalid span for %q: %+v", tok.Value, tok.Span)
		}
		if got := string(runes[tok.Span.Start:tok.Span.End]); got != tok.Value {
			t.Errorf("substring(%+v) = %q, token value = %q", tok.Span, got, tok.Value)
		}
	}

	word := findToken(t, tokens, token.TokenWord, "Niño")
	if word.Span != (token.Span{Start: 1, End: 5, Line: 1, Column: 2}) {
		t.Errorf("Niño span = %+v, want {Start:1 End:5 Line:1 Column:2}", word.Span)
	}
}

func TestLexerLineAndColumn(t *testing.T) {
	text := "hola\n¿mañana?"
	tokens, err := parser.NewLexer(text).Tokenize()
	if err != nil {
		t.Fatalf("Tokenize() error = %v", err)
	}

	manana := findToken(t, tokens, token.TokenWord, "mañana")
	if manana.Span.Line != 2 || manana.Span.Column != 2 {
		t.Errorf("mañana span = %+v, want line 2 column 2", manana.Span)
	}
}

func TestLexerNumbersAndSymbols(t *testing.T) {
	text := "Hay 123,45 € en 2026."
	tokens, err := parser.NewLexer(text).Tokenize()
	if err != nil {
		t.Fatalf("Tokenize() error = %v", err)
	}

	number := findToken(t, tokens, token.TokenNumber, "123,45")
	if number.Span.Start != 4 || number.Span.End != 10 {
		t.Errorf("123,45 span = %+v, want {Start:4 End:10}", number.Span)
	}

	symbol := findToken(t, tokens, token.TokenSymbol, "€")
	if symbol == nil {
		t.Error("expected euro symbol token")
	}
}

func TestLexerRejectsInvalidUTF8(t *testing.T) {
	lexer := parser.NewLexer(string([]byte{0xff, 0xfe}))
	if _, err := lexer.Tokenize(); err == nil {
		t.Fatal("Tokenize() expected invalid UTF-8 error")
	}
}

func findToken(t *testing.T, tokens []*token.Token, tokenType token.TokenType, value string) *token.Token {
	t.Helper()
	for _, tok := range tokens {
		if tok.Type == tokenType && tok.Value == value {
			return tok
		}
	}
	t.Fatalf("token %q of type %s not found", value, tokenType)
	return nil
}
