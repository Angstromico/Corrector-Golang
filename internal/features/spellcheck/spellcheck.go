package spellcheck

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
	"unicode"

	"corrector-ortografico/internal/core/ast"
	"corrector-ortografico/internal/core/diagnostic"
	"corrector-ortografico/internal/core/token"
)

const (
	spellcheckRuleID         = "SPELL_UNKNOWN_WORD"
	maxSpellcheckSuggestions = 5
)

// Spellchecker checks word tokens and suggests dictionary replacements.
type Spellchecker struct {
	dict      Dictionary
	suggester *Suggester
}

// NewSpellchecker creates a spellchecker that searches up to two edits away.
func NewSpellchecker(dict Dictionary) (*Spellchecker, error) {
	suggester, err := NewSuggester(dict, maxSymSpellDistance)
	if err != nil {
		return nil, fmt.Errorf("create spellchecker suggester: %w", err)
	}
	return &Spellchecker{dict: dict, suggester: suggester}, nil
}

// CheckToken returns a diagnostic for an unknown word token, if any.
func (sc *Spellchecker) CheckToken(tok *token.Token) *diagnostic.Diagnostic {
	if sc == nil || sc.dict == nil || sc.suggester == nil || tok == nil ||
		tok.Type != token.TokenWord || tok.Value == "" || isURLRun(tok.Value) {
		return nil
	}
	if sc.dict.Contains(tok.Value) {
		return nil
	}

	suggestions := sc.suggester.Suggest(tok.Value, maxSpellcheckSuggestions)
	for i := range suggestions {
		suggestions[i].Replacement = preserveCasing(tok.Value, suggestions[i].Replacement)
	}
	result := diagnostic.NewDiagnostic(
		fmt.Sprintf("%s:%d:%d", spellcheckRuleID, tok.Span.Start, tok.Span.End),
		spellcheckRuleID,
		diagnostic.SeverityError,
		tok.Span,
		fmt.Sprintf("Palabra desconocida: %q", tok.Value),
	)
	for _, suggestion := range suggestions {
		result.AddSuggestion(suggestion)
	}
	return result
}

// Check returns spelling diagnostics for the word tokens in a document.
func (sc *Spellchecker) Check(doc *ast.DocumentNode) []diagnostic.Diagnostic {
	diagnostics := make([]diagnostic.Diagnostic, 0)
	if sc == nil || doc == nil {
		return diagnostics
	}

	for _, paragraph := range doc.Paragraphs {
		if paragraph == nil {
			continue
		}
		tokens := paragraphTokens(paragraph)
		urlWords := urlWordMask(tokens)
		for i, tok := range tokens {
			if tok == nil || urlWords[i] {
				continue
			}
			if result := sc.CheckToken(tok); result != nil {
				diagnostics = append(diagnostics, *result)
			}
		}
	}
	return diagnostics
}

func paragraphTokens(paragraph *ast.ParagraphNode) []*token.Token {
	// Reassemble by source spans because sentence terminators may split a URL.
	tokens := make([]*token.Token, 0)
	seen := make(map[*token.Token]struct{})
	appendToken := func(tok *token.Token) {
		if tok == nil {
			return
		}
		if _, exists := seen[tok]; exists {
			return
		}
		seen[tok] = struct{}{}
		tokens = append(tokens, tok)
	}

	for _, sentence := range paragraph.Sentences {
		if sentence == nil {
			continue
		}
		if len(sentence.Tokens) > 0 {
			for _, tok := range sentence.Tokens {
				appendToken(tok)
			}
		} else {
			for _, phrase := range sentence.Phrases {
				if phrase == nil {
					continue
				}
				if len(phrase.Tokens) > 0 {
					for _, tok := range phrase.Tokens {
						appendToken(tok)
					}
					continue
				}
				appendToken(phrase.Head)
				for _, tok := range phrase.Modifiers {
					appendToken(tok)
				}
			}
		}
		appendToken(sentence.Terminator)
	}
	sort.SliceStable(tokens, func(i, j int) bool {
		return tokens[i].Span.Start < tokens[j].Span.Start
	})
	return tokens
}

func urlWordMask(tokens []*token.Token) []bool {
	marked := make([]bool, len(tokens))
	run := make([]int, 0)
	flush := func() {
		if len(run) == 0 {
			return
		}
		if !mayBeURL(tokens, run) {
			run = run[:0]
			return
		}
		var value strings.Builder
		for _, index := range run {
			value.WriteString(tokens[index].Value)
		}
		if isURLRun(value.String()) {
			for _, index := range run {
				if tokens[index].Type == token.TokenWord {
					marked[index] = true
				}
			}
		}
		run = run[:0]
	}

	var previous *token.Token
	for i, tok := range tokens {
		if tok == nil {
			flush()
			previous = nil
			continue
		}
		if tok.Type == token.TokenWhitespace ||
			previous != nil && previous.Span.End != tok.Span.Start {
			flush()
			if tok.Type == token.TokenWhitespace {
				previous = nil
				continue
			}
		}
		run = append(run, i)
		previous = tok
	}
	flush()
	return marked
}

func mayBeURL(tokens []*token.Token, run []int) bool {
	words, dots, slashes := 0, 0, 0
	for _, index := range run {
		tok := tokens[index]
		if tok.Type == token.TokenWord {
			words++
		}
		switch tok.Value {
		case ".":
			dots++
		case "/":
			slashes++
		}
	}
	return dots > 0 && words > 1 || slashes > 0 && words > 1 || slashes > 1 && words > 0
}

func isURLRun(value string) bool {
	value = strings.Trim(value, "()[]{}<>\"'")
	if value == "" {
		return false
	}

	parsed, err := url.Parse(value)
	if err == nil && parsed.Scheme != "" && parsed.Hostname() != "" {
		return true
	}
	parsed, err = url.Parse("//" + value)
	if err != nil {
		return false
	}
	host := strings.TrimSuffix(parsed.Hostname(), ".")
	return host != "" && (strings.Contains(host, ".") || parsed.Path != "" ||
		parsed.RawQuery != "" || parsed.Fragment != "")
}

func preserveCasing(original, replacement string) string {
	letters := make([]rune, 0, len(original))
	for _, r := range original {
		if unicode.IsLetter(r) {
			letters = append(letters, r)
		}
	}
	if len(letters) == 0 {
		return replacement
	}

	allUpper := true
	titleCase := unicode.IsUpper(letters[0])
	for i, r := range letters {
		if !unicode.IsUpper(r) {
			allUpper = false
		}
		if i > 0 && !unicode.IsLower(r) {
			titleCase = false
		}
	}
	if allUpper {
		return strings.ToUpper(replacement)
	}
	if titleCase {
		runes := []rune(replacement)
		for i, r := range runes {
			if unicode.IsLetter(r) {
				runes[i] = unicode.ToUpper(r)
				return string(runes)
			}
		}
	}
	return replacement
}
