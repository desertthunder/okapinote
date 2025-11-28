package main

import "testing"

func TestSearchBM25Order(t *testing.T) {
	corpus := buildTestCorpus(t)
	results := SearchBM25(corpus, Tokenize("information retrieval"), DefaultBM25Params)
	if len(results) < 2 {
		t.Fatalf("expected at least two results, got %d", len(results))
	}
	if results[0].Doc.Path != "doc1.md" {
		t.Fatalf("expected doc1.md as top bm25 result, got %s", results[0].Doc.Path)
	}
	if results[1].Doc.Path != "doc2.md" {
		t.Fatalf("expected doc2.md second, got %s", results[1].Doc.Path)
	}
}

func BenchmarkSearchBM25(b *testing.B) {
	corpus := buildTestCorpus(b)
	query := Tokenize("information retrieval ranking history data science archives search")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		SearchBM25(corpus, query, DefaultBM25Params)
	}
}
