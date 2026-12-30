package parser_test

import (
	"reflect"
	"testing"

	"corrector-ortografico/internal/core/token"
	"corrector-ortografico/internal/features/parser"
)

func TestPOSTaggerTagsPlanExamples(t *testing.T) {
	tests := []struct {
		text string
		want []tagExpectation
	}{
		{
			text: "el problema grave",
			want: []tagExpectation{
				{value: "el", pos: parser.POSDeterminer, lemma: "el", gender: parser.GenderMasculine, number: parser.NumberSingular},
				{value: "problema", pos: parser.POSNoun, lemma: "problema", gender: parser.GenderMasculine, number: parser.NumberSingular},
				{value: "grave", pos: parser.POSAdjective, lemma: "grave", number: parser.NumberSingular},
			},
		},
		{
			text: "la rápida gata",
			want: []tagExpectation{
				{value: "la", pos: parser.POSDeterminer, lemma: "la", gender: parser.GenderFeminine, number: parser.NumberSingular},
				{value: "rápida", pos: parser.POSAdjective, lemma: "rápido", gender: parser.GenderFeminine, number: parser.NumberSingular},
				{value: "gata", pos: parser.POSNoun, lemma: "gata", gender: parser.GenderFeminine, number: parser.NumberSingular},
			},
		},
		{
			text: "caminaban lentamente",
			want: []tagExpectation{
				{value: "caminaban", pos: parser.POSVerb, lemma: "caminar"},
				{value: "lentamente", pos: parser.POSAdverb, lemma: "lentamente"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			tokens, err := parser.NewLexer(tt.text).Tokenize()
			if err != nil {
				t.Fatalf("Tokenize() error = %v", err)
			}
			if err := parser.NewPOSTagger().Tag(tokens); err != nil {
				t.Fatalf("Tag() error = %v", err)
			}

			var got []tagExpectation
			for _, tok := range tokens {
				if tok.Type == token.TokenWhitespace {
					continue
				}
				got = append(got, tagExpectation{
					value:  tok.Value,
					pos:    parser.POSTag(tok.POSTag),
					lemma:  tok.Lemma,
					gender: tok.Feats[parser.FeatureGender],
					number: tok.Feats[parser.FeatureNumber],
				})
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("tagged tokens = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestPOSTaggerClosedClassesAndMorphologicalSuffixes(t *testing.T) {
	text := "los libros con canciones y amables"
	tokens, err := parser.NewLexer(text).Tokenize()
	if err != nil {
		t.Fatalf("Tokenize() error = %v", err)
	}
	if err := parser.NewPOSTagger().Tag(tokens); err != nil {
		t.Fatalf("Tag() error = %v", err)
	}

	want := map[string]tagExpectation{
		"los":       {pos: parser.POSDeterminer, lemma: "los", gender: parser.GenderMasculine, number: parser.NumberPlural},
		"libros":    {pos: parser.POSNoun, lemma: "libro", gender: parser.GenderMasculine, number: parser.NumberPlural},
		"con":       {pos: parser.POSPreposition, lemma: "con"},
		"canciones": {pos: parser.POSNoun, lemma: "canción", gender: parser.GenderFeminine, number: parser.NumberPlural},
		"y":         {pos: parser.POSConjunction, lemma: "y"},
		"amables":   {pos: parser.POSAdjective, lemma: "amable", number: parser.NumberPlural},
	}
	for _, tok := range tokens {
		expected, ok := want[tok.Value]
		if !ok {
			continue
		}
		got := tagExpectation{
			pos:    parser.POSTag(tok.POSTag),
			lemma:  tok.Lemma,
			gender: tok.Feats[parser.FeatureGender],
			number: tok.Feats[parser.FeatureNumber],
		}
		if got != expected {
			t.Errorf("%q tag = %#v, want %#v", tok.Value, got, expected)
		}
	}
}

func TestPOSTaggerPreservesTokenDataAndRejectsNilToken(t *testing.T) {
	originalSpan := token.Span{Start: 0, End: 4, Line: 1, Column: 1}
	tok := token.NewToken(token.TokenWord, "mano", originalSpan)
	if err := parser.NewPOSTagger().Tag([]*token.Token{tok}); err != nil {
		t.Fatalf("Tag() error = %v", err)
	}
	if tok.Type != token.TokenWord || tok.Value != "mano" || tok.Span != originalSpan {
		t.Fatalf("Tag() changed lexical token data: %+v", tok)
	}
	if tok.POSTag != string(parser.POSNoun) || tok.Feats[parser.FeatureGender] != parser.GenderFeminine {
		t.Errorf("mano tag = %+v, want feminine noun", tok)
	}
	if err := parser.NewPOSTagger().Tag([]*token.Token{nil}); err == nil {
		t.Fatal("Tag() expected an error for a nil token")
	}
}

func TestPOSTaggerSpanishNounGenderExceptionsAndSuffixes(t *testing.T) {
	tests := []struct {
		word   string
		gender string
	}{
		{word: "problema", gender: parser.GenderMasculine},
		{word: "sistemas", gender: parser.GenderMasculine},
		{word: "tema", gender: parser.GenderMasculine},
		{word: "idioma", gender: parser.GenderMasculine},
		{word: "clima", gender: parser.GenderMasculine},
		{word: "mapa", gender: parser.GenderMasculine},
		{word: "planeta", gender: parser.GenderMasculine},
		{word: "mano", gender: parser.GenderFeminine},
		{word: "foto", gender: parser.GenderFeminine},
		{word: "moto", gender: parser.GenderFeminine},
		{word: "radio", gender: parser.GenderFeminine},
		{word: "canción", gender: parser.GenderFeminine},
		{word: "decisión", gender: parser.GenderFeminine},
		{word: "ciudad", gender: parser.GenderFeminine},
		{word: "libertad", gender: parser.GenderFeminine},
		{word: "juventud", gender: parser.GenderFeminine},
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			tokens, err := parser.NewLexer(tt.word).Tokenize()
			if err != nil {
				t.Fatalf("Tokenize() error = %v", err)
			}
			if err := parser.NewPOSTagger().Tag(tokens); err != nil {
				t.Fatalf("Tag() error = %v", err)
			}
			if got := tokens[0].Feats[parser.FeatureGender]; got != tt.gender {
				t.Errorf("gender = %q, want %q", got, tt.gender)
			}
		})
	}
}

type tagExpectation struct {
	value  string
	pos    parser.POSTag
	lemma  string
	gender string
	number string
}
