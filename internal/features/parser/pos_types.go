package parser

// POSTag is a universal-style part-of-speech label used by the Spanish tagger.
type POSTag string

const (
	POSUnknown     POSTag = "X"
	POSNoun        POSTag = "NOUN"
	POSVerb        POSTag = "VERB"
	POSAdjective   POSTag = "ADJ"
	POSAdverb      POSTag = "ADV"
	POSDeterminer  POSTag = "DET"
	POSPronoun     POSTag = "PRON"
	POSPreposition POSTag = "ADP"
	POSConjunction POSTag = "CONJ"
	POSNumber      POSTag = "NUM"
	POSPunctuation POSTag = "PUNCT"
	POSWhitespace  POSTag = "SPACE"
	POSSymbol      POSTag = "SYM"
)

const (
	FeatureGender = "gender"
	FeatureNumber = "number"

	GenderMasculine = "masc"
	GenderFeminine  = "fem"
	NumberSingular  = "sing"
	NumberPlural    = "plur"
)
