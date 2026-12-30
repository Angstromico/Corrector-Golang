package dict

import _ "embed"

// SpanishWords contains the embedded Spanish lexicon with estimated frequencies.
//
//go:embed es_ES.words
var SpanishWords string
