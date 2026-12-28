package ast

import (
	"fmt"

	"corrector-ortografico/internal/core/token"
)

// Node is the base interface implemented by all AST nodes.
type Node interface {
	Span() token.Span
	Accept(v Visitor)
}

// PhraseType classifies syntactic phrases within a sentence.
type PhraseType int

const (
	PhraseOther PhraseType = iota
	PhraseNominal
	PhraseVerbal
	PhrasePrepositional
	PhraseAdverbial
)

// String returns a human-readable representation of PhraseType.
func (p PhraseType) String() string {
	switch p {
	case PhraseNominal:
		return "Nominal"
	case PhraseVerbal:
		return "Verbal"
	case PhrasePrepositional:
		return "Prepositional"
	case PhraseAdverbial:
		return "Adverbial"
	case PhraseOther:
		return "Other"
	default:
		return fmt.Sprintf("PhraseType(%d)", p)
	}
}

// DocumentNode represents the root of a parsed document.
type DocumentNode struct {
	Paragraphs []*ParagraphNode `json:"paragraphs"`
}

// Span returns the span covering all paragraphs in the document.
func (d *DocumentNode) Span() token.Span {
	if d == nil || len(d.Paragraphs) == 0 {
		return token.Span{}
	}
	var merged token.Span
	initialized := false
	for _, p := range d.Paragraphs {
		if p == nil {
			continue
		}
		s := p.Span()
		if !initialized {
			merged = s
			initialized = true
		} else {
			merged = merged.Merge(s)
		}
	}
	return merged
}

// Accept implements Node by walking the document with v.
func (d *DocumentNode) Accept(v Visitor) {
	Walk(v, d)
}

// ParagraphNode represents a paragraph containing one or more sentences.
type ParagraphNode struct {
	Index     int             `json:"index"`
	Sentences []*SentenceNode `json:"sentences"`
}

// Span returns the span covering all sentences in the paragraph.
func (p *ParagraphNode) Span() token.Span {
	if p == nil || len(p.Sentences) == 0 {
		return token.Span{}
	}
	var merged token.Span
	initialized := false
	for _, sent := range p.Sentences {
		if sent == nil {
			continue
		}
		s := sent.Span()
		if !initialized {
			merged = s
			initialized = true
		} else {
			merged = merged.Merge(s)
		}
	}
	return merged
}

// Accept implements Node by walking the paragraph with v.
func (p *ParagraphNode) Accept(v Visitor) {
	Walk(v, p)
}

// SentenceNode represents a sentence with its syntactic phrases, tokens, and optional terminator.
type SentenceNode struct {
	Phrases    []*PhraseNode  `json:"phrases"`
	Tokens     []*token.Token `json:"tokens"`
	Terminator *token.Token   `json:"terminator,omitempty"`
}

// Span returns the span covering the sentence's tokens and terminator,
// or its phrases if no tokens are populated directly.
func (s *SentenceNode) Span() token.Span {
	if s == nil {
		return token.Span{}
	}
	var merged token.Span
	initialized := false

	merge := func(sp token.Span) {
		if !initialized {
			merged = sp
			initialized = true
		} else {
			merged = merged.Merge(sp)
		}
	}

	if len(s.Tokens) > 0 {
		for _, tok := range s.Tokens {
			if tok != nil {
				merge(tok.Span)
			}
		}
	} else {
		for _, ph := range s.Phrases {
			if ph != nil {
				merge(ph.Span())
			}
		}
	}

	if s.Terminator != nil {
		merge(s.Terminator.Span)
	}

	return merged
}

// Accept implements Node by walking the sentence with v.
func (s *SentenceNode) Accept(v Visitor) {
	Walk(v, s)
}

// PhraseNode represents a syntactic phrase (e.g. nominal, verbal, prepositional).
type PhraseNode struct {
	Type      PhraseType     `json:"type"`
	Head      *token.Token   `json:"head,omitempty"`
	Modifiers []*token.Token `json:"modifiers,omitempty"`
	Tokens    []*token.Token `json:"tokens,omitempty"`
}

// Span returns the span covering the phrase's tokens, or its head and modifiers
// if Tokens is empty.
func (p *PhraseNode) Span() token.Span {
	if p == nil {
		return token.Span{}
	}
	var merged token.Span
	initialized := false

	merge := func(sp token.Span) {
		if !initialized {
			merged = sp
			initialized = true
		} else {
			merged = merged.Merge(sp)
		}
	}

	if len(p.Tokens) > 0 {
		for _, tok := range p.Tokens {
			if tok != nil {
				merge(tok.Span)
			}
		}
	} else {
		if p.Head != nil {
			merge(p.Head.Span)
		}
		for _, mod := range p.Modifiers {
			if mod != nil {
				merge(mod.Span)
			}
		}
	}

	return merged
}

// Accept implements Node by walking the phrase with v.
func (p *PhraseNode) Accept(v Visitor) {
	Walk(v, p)
}
