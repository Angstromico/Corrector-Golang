package spellcheck

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"sync"

	dictassets "corrector-ortografico/assets/dict"
	"golang.org/x/text/unicode/norm"
)

// Dictionary provides normalized word lookup and frequency information.
type Dictionary interface {
	Contains(word string) bool
	Frequency(word string) int
	Words() []string
}

type trieNode struct {
	children  map[rune]*trieNode
	frequency int
	terminal  bool
}

// TrieDictionary is an immutable Unicode trie of normalized words and frequencies.
type TrieDictionary struct {
	root  *trieNode
	words []string
}

var (
	defaultDictionaryOnce sync.Once
	defaultDictionary     *TrieDictionary
	defaultDictionaryErr  error
)

// NewTrieDictionaryFromReader parses rows in "word frequency" format.
func NewTrieDictionaryFromReader(reader io.Reader) (*TrieDictionary, error) {
	if reader == nil {
		return nil, fmt.Errorf("dictionary reader is nil")
	}

	dictionary := &TrieDictionary{root: &trieNode{}}
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if len(fields) != 2 {
			return nil, fmt.Errorf("dictionary line %d: expected word and frequency", lineNumber)
		}

		word := normalizeWord(fields[0])
		if word == "" {
			return nil, fmt.Errorf("dictionary line %d: word is empty after normalization", lineNumber)
		}
		frequency, err := strconv.Atoi(fields[1])
		if err != nil {
			return nil, fmt.Errorf("dictionary line %d: invalid frequency %q: %w", lineNumber, fields[1], err)
		}
		if frequency <= 0 {
			return nil, fmt.Errorf("dictionary line %d: frequency must be positive", lineNumber)
		}
		dictionary.insert(word, frequency)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read dictionary: %w", err)
	}

	sort.Strings(dictionary.words)
	return dictionary, nil
}

// NewDefaultDictionary loads the embedded Spanish lexicon once and returns the
// shared immutable dictionary.
func NewDefaultDictionary() (*TrieDictionary, error) {
	defaultDictionaryOnce.Do(func() {
		defaultDictionary, defaultDictionaryErr = NewTrieDictionaryFromReader(
			strings.NewReader(dictassets.SpanishWords),
		)
	})
	return defaultDictionary, defaultDictionaryErr
}

// Contains reports whether word is present after lowercase NFC normalization.
func (d *TrieDictionary) Contains(word string) bool {
	node := d.find(normalizeWord(word))
	return node != nil && node.terminal
}

// Frequency returns the stored frequency, or zero when word is absent.
func (d *TrieDictionary) Frequency(word string) int {
	node := d.find(normalizeWord(word))
	if node == nil || !node.terminal {
		return 0
	}
	return node.frequency
}

// Words returns a sorted copy of all normalized dictionary words.
func (d *TrieDictionary) Words() []string {
	if d == nil {
		return nil
	}
	return append([]string(nil), d.words...)
}

func (d *TrieDictionary) insert(word string, frequency int) {
	node := d.root
	for _, r := range word {
		if node.children == nil {
			node.children = make(map[rune]*trieNode)
		}
		if node.children[r] == nil {
			node.children[r] = &trieNode{}
		}
		node = node.children[r]
	}
	if !node.terminal {
		d.words = append(d.words, word)
		node.terminal = true
	}
	if frequency > node.frequency {
		node.frequency = frequency
	}
}

func (d *TrieDictionary) find(word string) *trieNode {
	if d == nil || d.root == nil || word == "" {
		return nil
	}
	node := d.root
	for _, r := range word {
		node = node.children[r]
		if node == nil {
			return nil
		}
	}
	return node
}

func normalizeWord(word string) string {
	return norm.NFC.String(strings.ToLower(norm.NFC.String(word)))
}
