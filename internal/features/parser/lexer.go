package parser

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"corrector-ortografico/internal/core/token"
)

// Lexer segments rune-based UTF-8 text into tokens with exact character spans.
type Lexer struct {
	input []rune
	pos   int
	line  int
	col   int
	valid bool
}

var spanishAbbreviations = map[string]struct{}{
	"dr.":   {},
	"dra.":  {},
	"ej.":   {},
	"etc.":  {},
	"sr.":   {},
	"sra.":  {},
	"srta.": {},
}

// NewLexer creates a lexer starting at line 1, column 1.
func NewLexer(text string) *Lexer {
	return &Lexer{
		input: []rune(text),
		line:  1,
		col:   1,
		valid: utf8.ValidString(text),
	}
}

// Tokenize returns all lexical tokens found in the input.
func (l *Lexer) Tokenize() ([]*token.Token, error) {
	if l == nil {
		return nil, fmt.Errorf("lexer is nil")
	}

	if !l.valid {
		return nil, fmt.Errorf("invalid UTF-8 input")
	}

	tokens := make([]*token.Token, 0)
	for l.pos < len(l.input) {
		r := l.input[l.pos]

		switch {
		case r == '\r' || r == '\n':
			tokens = append(tokens, l.scanWhitespace())
		case unicode.IsSpace(r):
			tokens = append(tokens, l.scanWhitespace())
		case isWordRune(r):
			tokens = append(tokens, l.scanWord())
		case unicode.IsDigit(r):
			tokens = append(tokens, l.scanNumber())
		case r == '¿' || r == '¡':
			tokens = append(tokens, l.scanSingle(token.TokenInvertedPunctuation))
		case r == '«' || r == '»':
			tokens = append(tokens, l.scanSingle(token.TokenPunctuation))
		case unicode.IsPunct(r):
			tokens = append(tokens, l.scanPunctuation())
		default:
			tokens = append(tokens, l.scanSingle(token.TokenSymbol))
		}
	}

	return tokens, nil
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsMark(r)
}

func (l *Lexer) scanWord() *token.Token {
	start := l.pos
	startLine := l.line
	startCol := l.col

	for l.pos < len(l.input) && (isWordRune(l.input[l.pos]) || l.input[l.pos] == '-') {
		if l.input[l.pos] == '-' {
			if l.pos+1 >= len(l.input) || !isWordRune(l.input[l.pos+1]) {
				break
			}
		}
		l.advance()
	}

	if l.pos < len(l.input) && l.input[l.pos] == '.' {
		candidate := strings.ToLower(string(l.input[start:l.pos])) + "."
		if _, ok := spanishAbbreviations[candidate]; ok {
			l.advance()
		}
	}

	return l.makeToken(token.TokenWord, start, startLine, startCol)
}

func (l *Lexer) scanNumber() *token.Token {
	start := l.pos
	startLine := l.line
	startCol := l.col

	for l.pos < len(l.input) && unicode.IsDigit(l.input[l.pos]) {
		l.advance()
	}

	// Support Spanish decimal separators without consuming sentence punctuation.
	if l.pos < len(l.input) &&
		(l.input[l.pos] == ',' || l.input[l.pos] == '.') &&
		l.pos+1 < len(l.input) &&
		unicode.IsDigit(l.input[l.pos+1]) {
		l.advance()
		for l.pos < len(l.input) && unicode.IsDigit(l.input[l.pos]) {
			l.advance()
		}
	}

	return l.makeToken(token.TokenNumber, start, startLine, startCol)
}

func (l *Lexer) scanWhitespace() *token.Token {
	start := l.pos
	startLine := l.line
	startCol := l.col

	for l.pos < len(l.input) {
		r := l.input[l.pos]
		if r == '\r' {
			l.advance()
			if l.pos < len(l.input) && l.input[l.pos] == '\n' {
				l.advance()
			}
			continue
		}
		if r == '\n' {
			l.advance()
			continue
		}
		if !unicode.IsSpace(r) {
			break
		}
		l.advance()
	}

	return l.makeToken(token.TokenWhitespace, start, startLine, startCol)
}

func (l *Lexer) scanPunctuation() *token.Token {
	r := l.input[l.pos]

	if r == '.' {
		start := l.pos
		startLine := l.line
		startCol := l.col

		l.advance()
		for l.pos < len(l.input) && l.input[l.pos] == '.' {
			l.advance()
		}
		return l.makeToken(token.TokenPunctuation, start, startLine, startCol)
	}

	return l.scanSingle(token.TokenPunctuation)
}

func (l *Lexer) scanSingle(tokenType token.TokenType) *token.Token {
	start := l.pos
	startLine := l.line
	startCol := l.col
	l.advance()
	return l.makeToken(tokenType, start, startLine, startCol)
}

func (l *Lexer) makeToken(tokenType token.TokenType, start, startLine, startCol int) *token.Token {
	value := string(l.input[start:l.pos])
	return token.NewToken(tokenType, value, token.Span{
		Start:  start,
		End:    l.pos,
		Line:   startLine,
		Column: startCol,
	})
}

func (l *Lexer) advance() {
	if l.pos >= len(l.input) {
		return
	}

	r := l.input[l.pos]
	l.pos++

	if r == '\r' {
		if l.pos < len(l.input) && l.input[l.pos] == '\n' {
			l.pos++
		}
		l.line++
		l.col = 1
		return
	}
	if r == '\n' {
		l.line++
		l.col = 1
		return
	}

	l.col++
}
