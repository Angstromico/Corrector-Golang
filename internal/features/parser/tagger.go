package parser

import (
	"fmt"
	"strings"

	"corrector-ortografico/internal/core/token"
)

type lexicalEntry struct {
	pos    POSTag
	lemma  string
	gender string
	number string
}

// POSTagger assigns POS labels, lemmas, and available gender/number features.
type POSTagger struct{}

var closedClass = buildClosedClass()

var adjectiveForms = map[string]string{
	"alto": "alto", "alta": "alto", "altos": "alto", "altas": "alto",
	"bajo": "bajo", "baja": "bajo", "bajos": "bajo", "bajas": "bajo",
	"blanco": "blanco", "blanca": "blanco", "blancos": "blanco", "blancas": "blanco",
	"bueno": "bueno", "buena": "bueno", "buenos": "bueno", "buenas": "bueno",
	"bonito": "bonito", "bonita": "bonito", "bonitos": "bonito", "bonitas": "bonito",
	"difícil": "difícil", "difíciles": "difícil",
	"fácil": "fácil", "fáciles": "fácil",
	"feliz": "feliz", "felices": "feliz",
	"fuerte": "fuerte", "fuertes": "fuerte",
	"grande": "grande", "grandes": "grande",
	"grave": "grave", "graves": "grave",
	"malo": "malo", "mala": "malo", "malos": "malo", "malas": "malo",
	"pequeño": "pequeño", "pequeña": "pequeño", "pequeños": "pequeño", "pequeñas": "pequeño",
	"rápido": "rápido", "rápida": "rápido", "rápidos": "rápido", "rápidas": "rápido",
	"nuevo": "nuevo", "nueva": "nuevo", "nuevos": "nuevo", "nuevas": "nuevo",
	"viejo": "viejo", "vieja": "viejo", "viejos": "viejo", "viejas": "viejo",
}

var masculineAExceptions = stringSet(
	"problema", "sistema", "tema", "idioma", "clima", "mapa", "planeta",
)

var feminineOExceptions = stringSet("mano", "foto", "moto", "radio")

// NewPOSTagger constructs a rule-based Spanish part-of-speech tagger.
func NewPOSTagger() *POSTagger {
	return &POSTagger{}
}

// Tag annotates each token in place. Token type, value, and span are preserved.
func (t *POSTagger) Tag(tokens []*token.Token) error {
	if t == nil {
		return fmt.Errorf("POS tagger is nil")
	}

	for i, tok := range tokens {
		if tok == nil {
			return fmt.Errorf("token at index %d is nil", i)
		}
		tagToken(tok)
	}
	return nil
}

func tagToken(tok *token.Token) {
	word := strings.ToLower(tok.Value)

	switch tok.Type {
	case token.TokenWord:
		if entry, ok := closedClass[word]; ok {
			setEntry(tok, entry)
			return
		}
		if strings.HasSuffix(word, "mente") && len([]rune(word)) > len([]rune("mente")) {
			setTag(tok, POSAdverb, word)
			return
		}
		if lemma, ok := adjectiveForms[word]; ok {
			setInflectedAdjective(tok, lemma)
			return
		}
		if lemma, ok := adjectiveBySuffix(word); ok {
			setInflectedAdjective(tok, lemma)
			return
		}
		if lemma, ok := verbLemma(word); ok {
			setTag(tok, POSVerb, lemma)
			return
		}
		setNoun(tok, word)
	case token.TokenWhitespace:
		setTag(tok, POSWhitespace, word)
	case token.TokenNumber:
		setTag(tok, POSNumber, word)
	case token.TokenPunctuation, token.TokenInvertedPunctuation:
		setTag(tok, POSPunctuation, word)
	case token.TokenSymbol:
		setTag(tok, POSSymbol, word)
	default:
		setTag(tok, POSUnknown, word)
	}
}

func setEntry(tok *token.Token, entry lexicalEntry) {
	setTag(tok, entry.pos, entry.lemma)
	if entry.gender != "" {
		tok.Feats[FeatureGender] = entry.gender
	}
	if entry.number != "" {
		tok.Feats[FeatureNumber] = entry.number
	}
}

func setTag(tok *token.Token, pos POSTag, lemma string) {
	tok.POSTag = string(pos)
	tok.Lemma = lemma
	if tok.Feats == nil {
		tok.Feats = make(map[string]string)
	}
	delete(tok.Feats, FeatureGender)
	delete(tok.Feats, FeatureNumber)
}

func setInflectedAdjective(tok *token.Token, lemma string) {
	setTag(tok, POSAdjective, lemma)
	gender, number := inferGenderNumber(tok.Value)
	if gender != "" {
		tok.Feats[FeatureGender] = gender
	}
	if number != "" {
		tok.Feats[FeatureNumber] = number
	}
}

func setNoun(tok *token.Token, word string) {
	lemma := word
	number := NumberSingular
	if strings.HasSuffix(word, "ciones") {
		lemma = strings.TrimSuffix(strings.TrimSuffix(word, "es"), "on") + "ón"
		number = NumberPlural
	} else if strings.HasSuffix(word, "siones") {
		lemma = strings.TrimSuffix(strings.TrimSuffix(word, "es"), "on") + "ón"
		number = NumberPlural
	} else if strings.HasSuffix(word, "ces") {
		lemma = strings.TrimSuffix(word, "ces") + "z"
		number = NumberPlural
	} else if strings.HasSuffix(word, "es") && len([]rune(word)) > 2 {
		lemma = strings.TrimSuffix(word, "es")
		number = NumberPlural
	} else if strings.HasSuffix(word, "s") && len([]rune(word)) > 1 {
		lemma = strings.TrimSuffix(word, "s")
		number = NumberPlural
	}

	gender := inferNounGender(lemma)
	setTag(tok, POSNoun, lemma)
	if gender != "" {
		tok.Feats[FeatureGender] = gender
	}
	tok.Feats[FeatureNumber] = number
}

func inferGenderNumber(word string) (string, string) {
	number := NumberSingular
	singular := word
	if strings.HasSuffix(word, "es") && len([]rune(word)) > 2 {
		singular = strings.TrimSuffix(word, "es")
		number = NumberPlural
	} else if strings.HasSuffix(word, "s") && len([]rune(word)) > 1 {
		singular = strings.TrimSuffix(word, "s")
		number = NumberPlural
	}

	gender := ""
	switch {
	case strings.HasSuffix(singular, "a"):
		gender = GenderFeminine
	case strings.HasSuffix(singular, "o"):
		gender = GenderMasculine
	}
	return gender, number
}

func inferNounGender(lemma string) string {
	switch {
	case masculineAExceptions[lemma]:
		return GenderMasculine
	case feminineOExceptions[lemma]:
		return GenderFeminine
	case strings.HasSuffix(lemma, "ción"),
		strings.HasSuffix(lemma, "sión"),
		strings.HasSuffix(lemma, "dad"),
		strings.HasSuffix(lemma, "tad"),
		strings.HasSuffix(lemma, "tud"):
		return GenderFeminine
	case strings.HasSuffix(lemma, "a"):
		return GenderFeminine
	case strings.HasSuffix(lemma, "o"):
		return GenderMasculine
	default:
		return ""
	}
}

func adjectiveBySuffix(word string) (string, bool) {
	candidates := []string{word}
	if strings.HasSuffix(word, "s") && len([]rune(word)) > 1 {
		candidates = append(candidates, strings.TrimSuffix(word, "s"))
	}
	if strings.HasSuffix(word, "es") && len([]rune(word)) > 2 {
		candidates = append(candidates, strings.TrimSuffix(word, "es"))
	}

	for _, singular := range candidates {
		if strings.HasSuffix(singular, "osa") || strings.HasSuffix(singular, "iva") {
			return strings.TrimSuffix(singular, "a") + "o", true
		}
		for _, suffix := range []string{"able", "ible", "al"} {
			if strings.HasSuffix(singular, suffix) {
				return singular, true
			}
		}
		if strings.HasSuffix(singular, "oso") || strings.HasSuffix(singular, "ivo") {
			return singular, true
		}
	}
	return "", false
}

func verbLemma(word string) (string, bool) {
	type ending struct {
		suffix string
		inf    string
	}
	endings := []ending{
		{"aríamos", "ar"}, {"eríamos", "er"}, {"iríamos", "ir"},
		{"ábamos", "ar"}, {"aríais", "ar"}, {"eríais", "er"}, {"iríais", "ir"},
		{"asteis", "ar"}, {"isteis", "er"}, {"isteis", "ir"},
		{"aremos", "ar"}, {"eremos", "er"}, {"iremos", "ir"},
		{"arían", "ar"}, {"erían", "er"}, {"irían", "ir"},
		{"ábamos", "ar"}, {"íamos", "er"}, {"íamos", "ir"},
		{"aste", "ar"}, {"iste", "er"}, {"iste", "ir"},
		{"aron", "ar"}, {"ieron", "er"}, {"ieron", "ir"},
		{"abas", "ar"}, {"aban", "ar"}, {"aba", "ar"},
		{"ías", "er"}, {"ían", "er"}, {"ía", "er"},
		{"ías", "ir"}, {"ían", "ir"}, {"ía", "ir"},
		{"ando", "ar"}, {"iendo", "er"}, {"iendo", "ir"},
		{"ado", "ar"}, {"ada", "ar"}, {"ados", "ar"}, {"adas", "ar"},
		{"ido", "er"}, {"ida", "er"}, {"idos", "er"}, {"idas", "er"},
		{"ido", "ir"}, {"ida", "ir"}, {"idos", "ir"}, {"idas", "ir"},
		{"aré", "ar"}, {"eré", "er"}, {"iré", "ir"},
		{"ará", "ar"}, {"erá", "er"}, {"irá", "ir"},
		{"amos", "ar"}, {"emos", "er"}, {"imos", "ir"},
		{"ar", "ar"}, {"er", "er"}, {"ir", "ir"},
	}
	for _, candidate := range endings {
		if strings.HasSuffix(word, candidate.suffix) && len([]rune(word)) > len([]rune(candidate.suffix)) {
			return strings.TrimSuffix(word, candidate.suffix) + candidate.inf, true
		}
	}
	return "", false
}

func buildClosedClass() map[string]lexicalEntry {
	entries := make(map[string]lexicalEntry)
	add := func(pos POSTag, lemma string, gender, number string, words ...string) {
		for _, word := range words {
			entries[word] = lexicalEntry{pos: pos, lemma: lemma, gender: gender, number: number}
		}
	}

	add(POSDeterminer, "el", GenderMasculine, NumberSingular, "el")
	add(POSDeterminer, "un", GenderMasculine, NumberSingular, "un")
	add(POSDeterminer, "este", GenderMasculine, NumberSingular, "este")
	add(POSDeterminer, "ese", GenderMasculine, NumberSingular, "ese")
	add(POSDeterminer, "aquel", GenderMasculine, NumberSingular, "aquel")
	add(POSDeterminer, "algún", GenderMasculine, NumberSingular, "algún")
	add(POSDeterminer, "ningún", GenderMasculine, NumberSingular, "ningún")
	add(POSDeterminer, "la", GenderFeminine, NumberSingular, "la")
	add(POSDeterminer, "una", GenderFeminine, NumberSingular, "una")
	add(POSDeterminer, "esta", GenderFeminine, NumberSingular, "esta")
	add(POSDeterminer, "esa", GenderFeminine, NumberSingular, "esa")
	add(POSDeterminer, "aquella", GenderFeminine, NumberSingular, "aquella")
	add(POSDeterminer, "alguna", GenderFeminine, NumberSingular, "alguna")
	add(POSDeterminer, "ninguna", GenderFeminine, NumberSingular, "ninguna")
	add(POSDeterminer, "los", GenderMasculine, NumberPlural, "los")
	add(POSDeterminer, "unos", GenderMasculine, NumberPlural, "unos")
	add(POSDeterminer, "estos", GenderMasculine, NumberPlural, "estos")
	add(POSDeterminer, "esos", GenderMasculine, NumberPlural, "esos")
	add(POSDeterminer, "aquellos", GenderMasculine, NumberPlural, "aquellos")
	add(POSDeterminer, "algunos", GenderMasculine, NumberPlural, "algunos")
	add(POSDeterminer, "ningunos", GenderMasculine, NumberPlural, "ningunos")
	add(POSDeterminer, "las", GenderFeminine, NumberPlural, "las")
	add(POSDeterminer, "unas", GenderFeminine, NumberPlural, "unas")
	add(POSDeterminer, "estas", GenderFeminine, NumberPlural, "estas")
	add(POSDeterminer, "esas", GenderFeminine, NumberPlural, "esas")
	add(POSDeterminer, "aquellas", GenderFeminine, NumberPlural, "aquellas")
	add(POSDeterminer, "algunas", GenderFeminine, NumberPlural, "algunas")
	add(POSDeterminer, "ningunas", GenderFeminine, NumberPlural, "ningunas")
	add(POSDeterminer, "lo", "", NumberSingular, "lo")
	add(POSDeterminer, "mi", "", NumberSingular, "mi")
	add(POSDeterminer, "mis", "", NumberPlural, "mis")
	add(POSDeterminer, "tu", "", NumberSingular, "tu")
	add(POSDeterminer, "tus", "", NumberPlural, "tus")
	add(POSDeterminer, "su", "", NumberSingular, "su")
	add(POSDeterminer, "sus", "", NumberPlural, "sus")
	add(POSDeterminer, "nuestro", GenderMasculine, NumberSingular, "nuestro")
	add(POSDeterminer, "nuestra", GenderFeminine, NumberSingular, "nuestra")
	add(POSDeterminer, "nuestro", GenderMasculine, NumberPlural, "nuestros")
	add(POSDeterminer, "nuestra", GenderFeminine, NumberPlural, "nuestras")

	add(POSPronoun, "yo", "", NumberSingular, "yo", "me", "mí", "conmigo")
	add(POSPronoun, "tú", "", NumberSingular, "tú", "te", "ti", "contigo")
	add(POSPronoun, "él", GenderMasculine, NumberSingular, "él")
	add(POSPronoun, "ella", GenderFeminine, NumberSingular, "ella")
	add(POSPronoun, "ello", "", NumberSingular, "ello")
	add(POSPronoun, "nosotros", GenderMasculine, NumberPlural, "nosotros")
	add(POSPronoun, "nosotras", GenderFeminine, NumberPlural, "nosotras")
	add(POSPronoun, "vosotros", GenderMasculine, NumberPlural, "vosotros")
	add(POSPronoun, "vosotras", GenderFeminine, NumberPlural, "vosotras")
	add(POSPronoun, "ellos", GenderMasculine, NumberPlural, "ellos")
	add(POSPronoun, "ellas", GenderFeminine, NumberPlural, "ellas")
	add(POSPronoun, "usted", "", NumberSingular, "usted")
	add(POSPronoun, "ustedes", "", NumberPlural, "ustedes")
	add(POSPronoun, "se", "", "", "se", "sí", "consigo")
	add(POSPronoun, "que", "", "", "que")
	add(POSPronoun, "quien", "", "", "quien")
	add(POSPronoun, "quien", "", NumberPlural, "quienes")
	add(POSPronoun, "cual", "", "", "cual")
	add(POSPronoun, "cual", "", NumberPlural, "cuales")
	add(POSPronoun, "algo", "", NumberSingular, "algo")
	add(POSPronoun, "nada", "", NumberSingular, "nada")
	add(POSPronoun, "alguien", "", "", "alguien")
	add(POSPronoun, "nadie", "", "", "nadie")

	for _, word := range []string{"a", "ante", "bajo", "cabe", "con", "contra", "de", "desde", "durante", "en", "entre", "hacia", "hasta", "mediante", "para", "por", "según", "sin", "so", "sobre", "tras", "versus", "vía"} {
		add(POSPreposition, word, "", "", word)
	}
	for _, word := range []string{"y", "e", "ni", "o", "u", "pero", "mas", "sino", "aunque", "porque", "pues", "si", "como", "cuando", "mientras"} {
		add(POSConjunction, word, "", "", word)
	}
	return entries
}

func stringSet(values ...string) map[string]bool {
	result := make(map[string]bool, len(values))
	for _, value := range values {
		result[value] = true
	}
	return result
}
