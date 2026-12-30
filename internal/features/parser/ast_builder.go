package parser

import (
	"fmt"
	"strings"

	"corrector-ortografico/internal/core/ast"
	"corrector-ortografico/internal/core/token"
)

var haberAuxiliaries = stringSet(
	"he", "has", "ha", "hay", "hemos", "habéis", "han",
	"había", "habías", "habíamos", "habíais", "habían",
	"hube", "hubiste", "hubo", "hubimos", "hubisteis", "hubieron",
	"habré", "habrás", "habrá", "habremos", "habréis", "habrán",
	"habría", "habrías", "habríamos", "habríais", "habrían",
	"haya", "hayas", "hayamos", "hayáis", "hayan",
	"hubiera", "hubieras", "hubiéramos", "hubierais", "hubieran",
	"hubiese", "hubieses", "hubiésemos", "hubieseis", "hubiesen",
	"hubiere", "hubieres", "hubiéremos", "hubiereis", "hubieren",
)

var irregularParticiples = stringSet(
	"abierto", "abierta", "abiertos", "abiertas",
	"cubierto", "cubierta", "cubiertos", "cubiertas",
	"dicho", "dicha", "dichos", "dichas",
	"escrito", "escrita", "escritos", "escritas",
	"hecho", "hecha", "hechos", "hechas",
	"muerto", "muerta", "muertos", "muertas",
	"puesto", "puesta", "puestos", "puestas",
	"resuelto", "resuelta", "resueltos", "resueltas",
	"roto", "rota", "rotos", "rotas",
	"visto", "vista", "vistos", "vistas",
	"vuelto", "vuelta", "vueltos", "vueltas",
	"satisfecho", "satisfecha", "satisfechos", "satisfechas",
	"impreso", "impresa", "impresos", "impresas",
	"frito", "frita", "fritos", "fritas",
)

// ASTBuilder assembles tagged tokens into a document syntax tree.
type ASTBuilder struct{}

// NewASTBuilder constructs an AST builder.
func NewASTBuilder() *ASTBuilder {
	return &ASTBuilder{}
}

// Build groups tokens into paragraphs, sentences, and syntactic phrases.
func (b *ASTBuilder) Build(tokens []*token.Token) (*ast.DocumentNode, error) {
	if b == nil {
		return nil, fmt.Errorf("AST builder is nil")
	}

	document := &ast.DocumentNode{}
	paragraph := &ast.ParagraphNode{Index: 0}
	sentenceTokens := make([]*token.Token, 0)

	appendSentence := func(terminator *token.Token) {
		content := trimWhitespace(sentenceTokens)
		if len(content) == 0 && terminator == nil {
			sentenceTokens = sentenceTokens[:0]
			return
		}
		content = append([]*token.Token(nil), content...)
		paragraph.Sentences = append(paragraph.Sentences, &ast.SentenceNode{
			Phrases:    buildPhrases(content),
			Tokens:     content,
			Terminator: terminator,
		})
		sentenceTokens = sentenceTokens[:0]
	}
	appendParagraph := func() {
		if len(paragraph.Sentences) == 0 {
			return
		}
		document.Paragraphs = append(document.Paragraphs, paragraph)
		paragraph = &ast.ParagraphNode{Index: len(document.Paragraphs)}
	}

	for i, tok := range tokens {
		if tok == nil {
			return nil, fmt.Errorf("token at index %d is nil", i)
		}
		if tok.Type == token.TokenWhitespace {
			if hasBlankLine(tok.Value) {
				appendSentence(nil)
				appendParagraph()
			} else if len(sentenceTokens) > 0 {
				sentenceTokens = append(sentenceTokens, tok)
			}
			continue
		}
		if isSentenceTerminator(tok) {
			appendSentence(tok)
			continue
		}
		sentenceTokens = append(sentenceTokens, tok)
	}

	appendSentence(nil)
	appendParagraph()
	return document, nil
}

func isSentenceTerminator(tok *token.Token) bool {
	if tok.Type != token.TokenPunctuation {
		return false
	}
	switch tok.Value {
	case ".", "?", "!", "...":
		return true
	default:
		return false
	}
}

func hasBlankLine(value string) bool {
	lineBreaks := 0
	for i := 0; i < len(value); i++ {
		if value[i] == '\r' {
			lineBreaks++
			if i+1 < len(value) && value[i+1] == '\n' {
				i++
			}
		} else if value[i] == '\n' {
			lineBreaks++
		}
		if lineBreaks >= 2 {
			return true
		}
	}
	return false
}

func trimWhitespace(tokens []*token.Token) []*token.Token {
	start := 0
	for start < len(tokens) && tokens[start].Type == token.TokenWhitespace {
		start++
	}
	end := len(tokens)
	for end > start && tokens[end-1].Type == token.TokenWhitespace {
		end--
	}
	return tokens[start:end]
}

func buildPhrases(tokens []*token.Token) []*ast.PhraseNode {
	phrases := make([]*ast.PhraseNode, 0)
	for i := 0; i < len(tokens); {
		if tokens[i].Type == token.TokenWhitespace {
			i++
			continue
		}

		if phrase, next, ok := buildVerbalPhrase(tokens, i); ok {
			phrases = append(phrases, phrase)
			i = next
			continue
		}
		if phrase, next, ok := buildNominalPhrase(tokens, i); ok {
			phrases = append(phrases, phrase)
			i = next
			continue
		}

		phrases = append(phrases, &ast.PhraseNode{
			Type:   ast.PhraseOther,
			Head:   tokens[i],
			Tokens: []*token.Token{tokens[i]},
		})
		i++
	}
	return phrases
}

func buildNominalPhrase(tokens []*token.Token, start int) (*ast.PhraseNode, int, bool) {
	cursor := start
	selected := make([]*token.Token, 0)

	if hasPOSTag(tokens[cursor], POSDeterminer) {
		selected = append(selected, tokens[cursor])
		cursor = nextNonWhitespace(tokens, cursor+1)
		for cursor < len(tokens) && hasPOSTag(tokens[cursor], POSAdjective) {
			selected = append(selected, tokens[cursor])
			cursor = nextNonWhitespace(tokens, cursor+1)
		}
	} else if !hasPOSTag(tokens[cursor], POSNoun) {
		return nil, start, false
	}

	if cursor >= len(tokens) || !hasPOSTag(tokens[cursor], POSNoun) {
		return nil, start, false
	}

	head := tokens[cursor]
	selected = append(selected, head)
	cursor = nextNonWhitespace(tokens, cursor+1)
	for cursor < len(tokens) && hasPOSTag(tokens[cursor], POSAdjective) {
		selected = append(selected, tokens[cursor])
		cursor = nextNonWhitespace(tokens, cursor+1)
	}

	modifiers := make([]*token.Token, 0, len(selected)-1)
	for _, tok := range selected {
		if tok != head {
			modifiers = append(modifiers, tok)
		}
	}
	return &ast.PhraseNode{
		Type:      ast.PhraseNominal,
		Head:      head,
		Modifiers: modifiers,
		Tokens:    selected,
	}, cursor, true
}

func buildVerbalPhrase(tokens []*token.Token, start int) (*ast.PhraseNode, int, bool) {
	if !isVerb(tokens[start]) {
		return nil, start, false
	}

	selected := []*token.Token{tokens[start]}
	cursor := nextNonWhitespace(tokens, start+1)
	for cursor < len(tokens) && isVerb(tokens[cursor]) {
		selected = append(selected, tokens[cursor])
		cursor = nextNonWhitespace(tokens, cursor+1)
	}

	head := selected[len(selected)-1]
	if isHaberAuxiliary(selected[0].Value) && len(selected) > 1 {
		for _, tok := range selected[1:] {
			if isParticiple(tok) {
				head = tok
				break
			}
		}
	}
	modifiers := make([]*token.Token, 0, len(selected)-1)
	for _, tok := range selected {
		if tok != head {
			modifiers = append(modifiers, tok)
		}
	}
	return &ast.PhraseNode{
		Type:      ast.PhraseVerbal,
		Head:      head,
		Modifiers: modifiers,
		Tokens:    selected,
	}, cursor, true
}

func nextNonWhitespace(tokens []*token.Token, index int) int {
	for index < len(tokens) && tokens[index].Type == token.TokenWhitespace {
		index++
	}
	return index
}

func hasPOSTag(tok *token.Token, pos POSTag) bool {
	return tok.POSTag == string(pos)
}

func isVerb(tok *token.Token) bool {
	return hasPOSTag(tok, POSVerb) || isHaberAuxiliary(tok.Value) || isIrregularParticiple(tok.Value)
}

func isHaberAuxiliary(value string) bool {
	return haberAuxiliaries[strings.ToLower(value)]
}

func isIrregularParticiple(value string) bool {
	return irregularParticiples[strings.ToLower(value)]
}

func isParticiple(tok *token.Token) bool {
	word := strings.ToLower(tok.Value)
	if isIrregularParticiple(word) {
		return true
	}
	if !hasPOSTag(tok, POSVerb) {
		return false
	}
	for _, suffix := range []string{"ado", "ada", "ados", "adas", "ido", "ida", "idos", "idas"} {
		if strings.HasSuffix(word, suffix) {
			return true
		}
	}
	return false
}
