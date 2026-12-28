package ast

import (
	"reflect"
	"testing"

	"corrector-ortografico/internal/core/token"
)

type spyVisitor struct {
	visited []string
	stopAt  string
}

func (s *spyVisitor) Visit(node Node) Visitor {
	if node == nil {
		s.visited = append(s.visited, "exit")
		return nil
	}

	var name string
	switch n := node.(type) {
	case *DocumentNode:
		name = "Document"
	case *ParagraphNode:
		name = "Paragraph"
	case *SentenceNode:
		name = "Sentence"
	case *PhraseNode:
		name = "Phrase:" + n.Type.String()
	default:
		name = "Unknown"
	}

	s.visited = append(s.visited, name)
	if s.stopAt != "" && name == s.stopAt {
		return nil
	}
	return s
}

func buildSampleDocument() *DocumentNode {
	tokLa := token.NewToken(token.TokenWord, "La", token.Span{Start: 0, End: 2, Line: 1, Column: 1})
	tokCasa := token.NewToken(token.TokenWord, "casa", token.Span{Start: 3, End: 7, Line: 1, Column: 4})
	tokBlanca := token.NewToken(token.TokenWord, "blanca", token.Span{Start: 8, End: 14, Line: 1, Column: 9})
	tokDot := token.NewToken(token.TokenPunctuation, ".", token.Span{Start: 14, End: 15, Line: 1, Column: 15})

	phrase := &PhraseNode{
		Type:      PhraseNominal,
		Head:      tokCasa,
		Modifiers: []*token.Token{tokLa, tokBlanca},
		Tokens:    []*token.Token{tokLa, tokCasa, tokBlanca},
	}

	sentence := &SentenceNode{
		Phrases:    []*PhraseNode{phrase},
		Tokens:     []*token.Token{tokLa, tokCasa, tokBlanca},
		Terminator: tokDot,
	}

	paragraph := &ParagraphNode{
		Index:     0,
		Sentences: []*SentenceNode{sentence},
	}

	return &DocumentNode{
		Paragraphs: []*ParagraphNode{paragraph},
	}
}

func TestWalkOrder(t *testing.T) {
	doc := buildSampleDocument()
	spy := &spyVisitor{}

	doc.Accept(spy)

	want := []string{
		"Document",
		"Paragraph",
		"Sentence",
		"Phrase:Nominal",
		"exit", // Phrase:Nominal
		"exit", // Sentence
		"exit", // Paragraph
		"exit", // Document
	}

	if !reflect.DeepEqual(spy.visited, want) {
		t.Fatalf("unexpected visit order:\ngot:  %v\nwant: %v", spy.visited, want)
	}
}

func TestWalkStopSubtree(t *testing.T) {
	doc := buildSampleDocument()
	spy := &spyVisitor{stopAt: "Paragraph"}

	Walk(spy, doc)

	want := []string{
		"Document",
		"Paragraph",
		"exit", // Document
	}

	if !reflect.DeepEqual(spy.visited, want) {
		t.Fatalf("unexpected visit order when pruning subtree:\ngot:  %v\nwant: %v", spy.visited, want)
	}
}

func TestWalkNilSafety(t *testing.T) {
	spy := &spyVisitor{}
	Walk(nil, buildSampleDocument())
	Walk(spy, nil)
	if len(spy.visited) != 0 {
		t.Fatalf("expected no visits, got %v", spy.visited)
	}
}

func TestNodeSpans(t *testing.T) {
	doc := buildSampleDocument()
	wantSpan := token.Span{Start: 0, End: 15, Line: 1, Column: 1}

	if got := doc.Span(); got != wantSpan {
		t.Errorf("DocumentNode.Span() = %+v, want %+v", got, wantSpan)
	}
	if got := doc.Paragraphs[0].Span(); got != wantSpan {
		t.Errorf("ParagraphNode.Span() = %+v, want %+v", got, wantSpan)
	}
	if got := doc.Paragraphs[0].Sentences[0].Span(); got != wantSpan {
		t.Errorf("SentenceNode.Span() = %+v, want %+v", got, wantSpan)
	}

	wantPhraseSpan := token.Span{Start: 0, End: 14, Line: 1, Column: 1}
	if got := doc.Paragraphs[0].Sentences[0].Phrases[0].Span(); got != wantPhraseSpan {
		t.Errorf("PhraseNode.Span() = %+v, want %+v", got, wantPhraseSpan)
	}

	// Empty nodes should return zero span.
	if got := (&DocumentNode{}).Span(); got != (token.Span{}) {
		t.Errorf("empty DocumentNode.Span() = %+v, want zero", got)
	}
	if got := (&ParagraphNode{}).Span(); got != (token.Span{}) {
		t.Errorf("empty ParagraphNode.Span() = %+v, want zero", got)
	}
	if got := (&SentenceNode{}).Span(); got != (token.Span{}) {
		t.Errorf("empty SentenceNode.Span() = %+v, want zero", got)
	}
	if got := (&PhraseNode{}).Span(); got != (token.Span{}) {
		t.Errorf("empty PhraseNode.Span() = %+v, want zero", got)
	}
}

func TestPhraseNodeSpanFallback(t *testing.T) {
	head := token.NewToken(token.TokenWord, "casa", token.Span{Start: 3, End: 7, Line: 1, Column: 4})
	mod := token.NewToken(token.TokenWord, "La", token.Span{Start: 0, End: 2, Line: 1, Column: 1})
	ph := &PhraseNode{
		Type:      PhraseNominal,
		Head:      head,
		Modifiers: []*token.Token{mod},
	}

	want := token.Span{Start: 0, End: 7, Line: 1, Column: 1}
	if got := ph.Span(); got != want {
		t.Errorf("PhraseNode.Span() fallback = %+v, want %+v", got, want)
	}
}

func TestPhraseTypeString(t *testing.T) {
	cases := []struct {
		pt   PhraseType
		want string
	}{
		{PhraseNominal, "Nominal"},
		{PhraseVerbal, "Verbal"},
		{PhrasePrepositional, "Prepositional"},
		{PhraseAdverbial, "Adverbial"},
		{PhraseOther, "Other"},
		{PhraseType(99), "PhraseType(99)"},
	}

	for _, tc := range cases {
		if got := tc.pt.String(); got != tc.want {
			t.Errorf("PhraseType(%d).String() = %q, want %q", tc.pt, got, tc.want)
		}
	}
}
