# Spanish frequency lexicon attribution

`es_ES.words` is derived from the Spanish dataset in
[wordhoard 0.1.0 by natema](https://github.com/natema/wordhoard/releases/tag/v0.1.0).
The source dataset is licensed under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

The source combines frequency data from
[OpenSubtitles-2018](https://github.com/hermitdave/FrequencyWords) with
lemmatization from [spaCy](https://spacy.io) and word forms derived from
Wiktionary through [kaikki.org](https://kaikki.org/) /
[wiktextract](https://github.com/tatuylonen/wiktextract). See
[wordhoard's notice](https://github.com/natema/wordhoard/blob/main/NOTICE.md)
for the upstream attribution requirements.

Changes made for this asset: entries were normalized to lowercase NFC, limited
to words using the Spanish alphabet (including `ñ` and `ü`) and internal
hyphens, and exported as `word frequency` rows.
Source lemma counts are retained; counts for additional forms are estimated by
dividing the source lemma count across its listed forms. Duplicate spellings
keep the highest available count. This derived data file is distributed under
CC BY-SA 4.0; the license text is included in [`LICENSE`](./LICENSE).
This data license applies to `es_ES.words` and its adaptations, not to the
Go source files.
