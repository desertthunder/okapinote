package main

import (
	"math"
	"testing"
)

func TestSearchTFIDFOrder(t *testing.T) {
	corpus := buildTestCorpus(t)
	results := SearchTFIDF(corpus, Tokenize("information retrieval"))
	if len(results) < 2 {
		t.Fatalf("expected at least two results, got %d", len(results))
	}

	if results[0].Doc.Path != "doc1.md" {
		t.Fatalf("expected doc1.md first, got %s", results[0].Doc.Path)
	}
	if results[1].Doc.Path != "doc2.md" {
		t.Fatalf("expected doc2.md second, got %s", results[1].Doc.Path)
	}

	want := 0.6865121046
	if math.Abs(results[0].Score-want) > 1e-6 {
		t.Fatalf("doc1 score=%f want %f", results[0].Score, want)
	}
}

func BenchmarkSearchTFIDF(b *testing.B) {
	corpus := buildTestCorpus(b)
	query := Tokenize("information retrieval ranking history data science archives search")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		SearchTFIDF(corpus, query)
	}
}
