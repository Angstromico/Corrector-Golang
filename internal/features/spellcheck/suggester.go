package spellcheck

import (
	"fmt"
	"hash/maphash"
	"sort"
	"unicode/utf8"

	"corrector-ortografico/internal/core/diagnostic"
)

const maxSymSpellDistance = 2

// Suggester generates spelling candidates using a SymSpell delete index.
type Suggester struct {
	dict          Dictionary
	maxDistance   int
	words         []string
	frequencies   []int
	hashSeed      maphash.Seed
	deleteHashes  []uint64
	deleteWordIDs []uint32
}

// NewSuggester builds a reusable SymSpell index for the dictionary.
func NewSuggester(dict Dictionary, maxDistance int) (*Suggester, error) {
	if dict == nil {
		return nil, fmt.Errorf("dictionary is nil")
	}
	if maxDistance < 0 || maxDistance > maxSymSpellDistance {
		return nil, fmt.Errorf("max distance must be between 0 and %d", maxSymSpellDistance)
	}

	words := dict.Words()
	for i, word := range words {
		words[i] = normalizeWord(word)
	}
	sort.Strings(words)
	words = uniqueWords(words)
	entryCapacity := deleteVariantCapacity(words, maxDistance)

	suggester := &Suggester{
		dict:          dict,
		maxDistance:   maxDistance,
		words:         words,
		frequencies:   make([]int, len(words)),
		hashSeed:      maphash.MakeSeed(),
		deleteHashes:  make([]uint64, 0, entryCapacity),
		deleteWordIDs: make([]uint32, 0, entryCapacity),
	}
	seenHashes := make(map[uint64]struct{})
	for index, word := range words {
		clear(seenHashes)
		suggester.frequencies[index] = dict.Frequency(word)
		suggester.addWordDeletes(word, uint32(index), seenHashes)
	}
	sort.Sort(deleteEntries{suggester.deleteHashes, suggester.deleteWordIDs})
	return suggester, nil
}

// Suggest returns up to maxSuggestions candidates, ordered by edit distance
// and then by descending dictionary frequency.
func (s *Suggester) Suggest(word string, maxSuggestions int) []diagnostic.Suggestion {
	if s == nil || s.dict == nil || maxSuggestions <= 0 {
		return nil
	}
	normalized := normalizeWord(word)
	if normalized == "" || s.dict.Contains(normalized) {
		return nil
	}

	candidateIDs := make(map[uint32]struct{})
	for _, deleted := range deleteVariants(normalized, s.maxDistance) {
		hash := maphash.String(s.hashSeed, deleted)
		position := sort.Search(len(s.deleteHashes), func(i int) bool {
			return s.deleteHashes[i] >= hash
		})
		for ; position < len(s.deleteHashes) && s.deleteHashes[position] == hash; position++ {
			candidateIDs[s.deleteWordIDs[position]] = struct{}{}
		}
	}

	candidates := make([]rankedCandidate, 0, len(candidateIDs))
	for candidateID := range candidateIDs {
		index := int(candidateID)
		candidate := s.words[index]
		// Exact distance checking rejects unrelated entries sharing a hash.
		distance := DamerauLevenshtein(normalized, candidate)
		if distance == 0 || distance > s.maxDistance {
			continue
		}
		candidates = append(candidates, rankedCandidate{
			word:      candidate,
			frequency: s.frequencies[index],
			distance:  distance,
		})
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].distance != candidates[j].distance {
			return candidates[i].distance < candidates[j].distance
		}
		if candidates[i].frequency != candidates[j].frequency {
			return candidates[i].frequency > candidates[j].frequency
		}
		return candidates[i].word < candidates[j].word
	})
	if len(candidates) > maxSuggestions {
		candidates = candidates[:maxSuggestions]
	}

	suggestions := make([]diagnostic.Suggestion, len(candidates))
	for i, candidate := range candidates {
		suggestions[i] = diagnostic.Suggestion{
			Replacement: candidate.word,
			Confidence:  float64(s.maxDistance-candidate.distance+1) / float64(s.maxDistance+1),
		}
	}
	return suggestions
}

type rankedCandidate struct {
	word      string
	frequency int
	distance  int
}

type deleteEntries struct {
	hashes  []uint64
	wordIDs []uint32
}

func (entries deleteEntries) Len() int {
	return len(entries.hashes)
}

func (entries deleteEntries) Less(i, j int) bool {
	if entries.hashes[i] != entries.hashes[j] {
		return entries.hashes[i] < entries.hashes[j]
	}
	return entries.wordIDs[i] < entries.wordIDs[j]
}

func (entries deleteEntries) Swap(i, j int) {
	entries.hashes[i], entries.hashes[j] = entries.hashes[j], entries.hashes[i]
	entries.wordIDs[i], entries.wordIDs[j] = entries.wordIDs[j], entries.wordIDs[i]
}

func (s *Suggester) addWordDeletes(word string, wordID uint32, seen map[uint64]struct{}) {
	s.addPosting(maphash.String(s.hashSeed, word), wordID, seen)
	if s.maxDistance == 0 {
		return
	}

	runes := []rune(word)
	offsets := make([]int, 0, len(runes)+1)
	for offset := range word {
		offsets = append(offsets, offset)
	}
	offsets = append(offsets, len(word))
	scratch := make([]byte, 0, len(word))
	for i := range runes {
		scratch = deleteVariantBytes(word, offsets, i, -1, scratch)
		s.addPostingBytes(scratch, wordID, seen)
	}
	if s.maxDistance == 1 {
		return
	}
	for i := 0; i < len(runes); i++ {
		for j := i + 1; j < len(runes); j++ {
			scratch = deleteVariantBytes(word, offsets, i, j, scratch)
			s.addPostingBytes(scratch, wordID, seen)
		}
	}
}

func (s *Suggester) addPosting(hash uint64, wordID uint32, seen map[uint64]struct{}) {
	s.addPostingHash(hash, wordID, seen)
}

func (s *Suggester) addPostingBytes(key []byte, wordID uint32, seen map[uint64]struct{}) {
	s.addPostingHash(maphash.Bytes(s.hashSeed, key), wordID, seen)
}

func (s *Suggester) addPostingHash(hash uint64, wordID uint32, seen map[uint64]struct{}) {
	if _, exists := seen[hash]; exists {
		return
	}
	seen[hash] = struct{}{}
	s.deleteHashes = append(s.deleteHashes, hash)
	s.deleteWordIDs = append(s.deleteWordIDs, wordID)
}

func uniqueWords(words []string) []string {
	unique := words[:0]
	for _, word := range words {
		if word == "" || len(unique) > 0 && unique[len(unique)-1] == word {
			continue
		}
		unique = append(unique, word)
	}
	return unique
}

func deleteVariantCapacity(words []string, maxDistance int) int {
	capacity := 0
	for _, word := range words {
		length := utf8.RuneCountInString(word)
		capacity++
		if maxDistance > 0 {
			capacity += length
		}
		if maxDistance > 1 {
			capacity += length * (length - 1) / 2
		}
	}
	return capacity
}

func deleteVariants(word string, maxDistance int) []string {
	runes := []rune(word)
	capacity := 1 + len(runes)
	if maxDistance > 1 {
		capacity += len(runes) * (len(runes) - 1) / 2
	}
	variants := make([]string, 0, capacity)
	variants = append(variants, word)
	seen := map[string]struct{}{word: {}}
	if maxDistance == 0 {
		return variants
	}

	offsets := make([]int, 0, len(runes)+1)
	for offset := range word {
		offsets = append(offsets, offset)
	}
	offsets = append(offsets, len(word))
	add := func(first, second int) {
		variant := deleteCharacters(word, offsets, first, second)
		if _, exists := seen[variant]; exists {
			return
		}
		seen[variant] = struct{}{}
		variants = append(variants, variant)
	}
	for i := range runes {
		add(i, -1)
	}
	if maxDistance == 1 {
		return variants
	}
	for i := 0; i < len(runes); i++ {
		for j := i + 1; j < len(runes); j++ {
			add(i, j)
		}
	}
	return variants
}

func deleteCharacters(word string, offsets []int, first, second int) string {
	return string(deleteVariantBytes(word, offsets, first, second, make([]byte, 0, len(word))))
}

func deleteVariantBytes(word string, offsets []int, first, second int, deleted []byte) []byte {
	firstStart, firstEnd := offsets[first], offsets[first+1]
	deleted = deleted[:0]
	deleted = append(deleted, word[:firstStart]...)
	if second < 0 {
		return append(deleted, word[firstEnd:]...)
	}
	secondStart, secondEnd := offsets[second], offsets[second+1]
	deleted = append(deleted, word[firstEnd:secondStart]...)
	return append(deleted, word[secondEnd:]...)
}
