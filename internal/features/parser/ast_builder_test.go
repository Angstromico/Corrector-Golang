package parser_test

import (
	"strings"
	"testing"

	"corrector-ortografico/internal/core/ast"
	"corrector-ortografico/internal/core/token"
	"corrector-ortografico/internal/features/parser"
)

func TestASTBuilderBuildsTwoParagraphsAndFourSentences(t *testing.T) {
	tokens := tokenizeAndTag(t, "Dr. Pérez llegó. ¿Todo bien?\n\nOtra frase. Final.")

	document, err := parser.NewASTBuilder().Build(tokens)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if len(document.Paragraphs) != 2 {
		t.Fatalf("paragraph count = %d, want 2", len(document.Paragraphs))
	}
	if document.Paragraphs[0].Index != 0 || document.Paragraphs[1].Index != 1 {
		t.Errorf("paragraph indices = %d, %d; want 0, 1", document.Paragraphs[0].Index, document.Paragraphs[1].Index)
	}
	if got := len(document.Paragraphs[0].Sentences) + len(document.Paragraphs[1].Sentences); got != 4 {
		t.Errorf("sentence count = %d, want 4", got)
	}

	first := document.Paragraphs[0].Sentences[0]
	if first.Terminator == nil || first.Terminator.Value != "." {
		t.Errorf("first sentence terminator = %v, want period", first.Terminator)
	}
	if got := first.Tokens[0].Value; got != "Dr." {
		t.Errorf("first sentence begins with %q, want Dr.; abbreviation was split", got)
	}
}

func TestASTBuilderChunksNominalAndVerbalPhrases(t *testing.T) {
	tokens := tokenizeAndTag(t, "la casa blanca ha cantado. Ha escrito.")

	document, err := parser.NewASTBuilder().Build(tokens)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	sentence := document.Paragraphs[0].Sentences[0]
	var nominal, verbal *ast.PhraseNode
	for _, phrase := range sentence.Phrases {
		switch phrase.Type {
		case ast.PhraseNominal:
			nominal = phrase
		case ast.PhraseVerbal:
			verbal = phrase
		}
	}
	if nominal == nil {
		t.Fatal("expected a nominal phrase")
	}
	if nominal.Head.Value != "casa" {
		t.Errorf("nominal head = %q, want casa", nominal.Head.Value)
	}
	if got := phraseValues(nominal.Tokens); got != "la casa blanca" {
		t.Errorf("nominal phrase tokens = %q, want %q", got, "la casa blanca")
	}
	if verbal == nil {
		t.Fatal("expected a verbal phrase")
	}
	if verbal.Head.Value != "cantado" {
		t.Errorf("verbal head = %q, want main participle cantado", verbal.Head.Value)
	}
	if got := phraseValues(verbal.Tokens); got != "ha cantado" {
		t.Errorf("verbal phrase tokens = %q, want %q", got, "ha cantado")
	}
	var irregularVerb *ast.PhraseNode
	for _, phrase := range document.Paragraphs[0].Sentences[1].Phrases {
		if phrase.Type == ast.PhraseVerbal {
			irregularVerb = phrase
			break
		}
	}
	if irregularVerb == nil || irregularVerb.Head.Value != "escrito" {
		t.Errorf("irregular auxiliary phrase = %#v, want head escrito", irregularVerb)
	}
}

func TestASTBuilderRecognizesTerminalPunctuationAndCRLFParagraphs(t *testing.T) {
	tokens := tokenizeAndTag(t, "Uno... Dos! Tres?\r\nCuatro.\r\n\r\nCinco.")
	document, err := parser.NewASTBuilder().Build(tokens)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if len(document.Paragraphs) != 2 {
		t.Fatalf("paragraph count = %d, want 2", len(document.Paragraphs))
	}
	if got := len(document.Paragraphs[0].Sentences); got != 4 {
		t.Errorf("first paragraph sentence count = %d, want 4", got)
	}
	if got := document.Paragraphs[0].Sentences[0].Terminator.Value; got != "..." {
		t.Errorf("ellipsis terminator = %q, want ...", got)
	}
	if got := document.Paragraphs[0].Sentences[1].Terminator.Value; got != "!" {
		t.Errorf("exclamation terminator = %q, want !", got)
	}
}

func TestASTBuilderHandlesEmptyAndInvalidInput(t *testing.T) {
	document, err := parser.NewASTBuilder().Build(nil)
	if err != nil {
		t.Fatalf("Build(nil) error = %v", err)
	}
	if document == nil || len(document.Paragraphs) != 0 {
		t.Errorf("Build(nil) = %#v, want an empty document", document)
	}
	if _, err := parser.NewASTBuilder().Build([]*token.Token{nil}); err == nil {
		t.Fatal("Build() expected an error for a nil token")
	}
	if _, err := (*parser.ASTBuilder)(nil).Build(nil); err == nil {
		t.Fatal("Build() expected an error for a nil builder")
	}
}

func tokenizeAndTag(t *testing.T, text string) []*token.Token {
	t.Helper()
	tokens, err := parser.NewLexer(text).Tokenize()
	if err != nil {
		t.Fatalf("Tokenize() error = %v", err)
	}
	if err := parser.NewPOSTagger().Tag(tokens); err != nil {
		t.Fatalf("Tag() error = %v", err)
	}
	return tokens
}

func phraseValues(tokens []*token.Token) string {
	values := make([]string, len(tokens))
	for i, tok := range tokens {
		values[i] = tok.Value
	}
	return strings.Join(values, " ")
}
