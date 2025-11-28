package main

import (
	"math"
	"path/filepath"
	"testing"
)

func TestBuildCorpusStats(t *testing.T) {
	corpus := buildTestCorpus(t)
	if corpus.N != 3 {
		t.Fatalf("N=%d want 3", corpus.N)
	}

	wantAvg := 25.0 / 3.0
	if math.Abs(corpus.AvgLen-wantAvg) > 1e-9 {
		t.Fatalf("AvgLen=%f want %f", corpus.AvgLen, wantAvg)
	}

	if got := corpus.DF["inform"]; got != 3 {
		t.Fatalf("DF[inform]=%d want 3", got)
	}
	if got := corpus.DF["retriev"]; got != 2 {
		t.Fatalf("DF[retriev]=%d want 2", got)
	}

	doc1 := corpus.Docs[0]
	if doc1.Length != 9 {
		t.Fatalf("doc1 length=%d want 9", doc1.Length)
	}
	if len(doc1.Terms) != doc1.Length {
		t.Fatalf("terms len=%d want %d", len(doc1.Terms), doc1.Length)
	}
}

func buildTestCorpus(tb testing.TB) *Corpus {
	tb.Helper()
	root := filepath.Join("fixtures", "corpus1")
	corpus, err := BuildCorpus(root)
	if err != nil {
		tb.Fatalf("BuildCorpus error: %v", err)
	}
	return corpus
}
