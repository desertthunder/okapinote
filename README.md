# okapinote

A Go CLI that indexes a directory of Markdown files and lets you search them using both TF-IDF and Okapi BM25.

## Installation

```sh
go install github.com/desertthunder/okapinote@latest
```

This installs the `okapinote` binary into your `$GOBIN` (defaults to `$HOME/go/bin`).
Make sure that directory is on your `$PATH`.

## Usage

### Index a directory

```sh
okapinote index notes/ --index .okapinote/index.json
```

This walks `notes/`, converts Markdown to plain text, tokenizes every document, and writes a JSON index (documents, document frequencies, avg length) under `.okapinote/index.json`.

### Search

```sh
okapinote search "information retrieval" --index .okapinote/index.json
okapinote search "\"information retrieval\" bm25" --method bm25 --limit 5
okapinote search "vector \"knowledge graph\"" --json
```

- The tokenizer is Unicode-aware and strips English stopwords.
- Quoted phrases (e.g. `"knowledge graph"`) must appear verbatim in matching documents.
- `--method` accepts `tfidf`, `bm25`, or `both`.
- `--json` emits machine-readable results for scripting.

### Explain scores

```sh
okapinote explain notes/doc1.md "\"information retrieval\" bm25"
```

This prints each query term's TF, IDF, TF-IDF contribution, BM25 IDF, and BM25 contribution, plus totals.
If a quoted phrase is missing from the document you'll see a warning.

## Documentation

- [Helper Scripts](./docs/helper-scripts.md) - Using the `scripts/parse.py` helper and fixture files
- [Tokenization & Phrase Queries](./docs/tokenization.md) - How text is tokenized and phrases are matched
- [TF-IDF](./docs/tfidf.md) - Term Frequency-Inverse Document Frequency weighting scheme
- [BM25](./docs/bm25.md) - Okapi BM25 probabilistic ranking function
- [Porter Stemming](./docs/porter-stemming.md) - The Porter stemming algorithm for term normalization
- [Current Limitations](./docs/limitations.md) - Known limitations and future improvements
