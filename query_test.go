package main

import (
	"reflect"
	"testing"
)

func TestParseQuery(t *testing.T) {
	spec := ParseQuery(`"information retrieval" bm25 ranking`)
	wantTerms := []string{"inform", "retriev", "bm25", "rank"}
	if !reflect.DeepEqual(spec.Terms, wantTerms) {
		t.Fatalf("terms mismatch: got %v want %v", spec.Terms, wantTerms)
	}
	wantPhrase := [][]string{{"inform", "retriev"}}
	if !reflect.DeepEqual(spec.Phrases, wantPhrase) {
		t.Fatalf("phrases mismatch: got %v want %v", spec.Phrases, wantPhrase)
	}
}

func TestParseQueryUnbalancedQuotes(t *testing.T) {
	spec := ParseQuery(`"token analyzer`)
	if len(spec.Phrases) != 1 {
		t.Fatalf("expected 1 phrase, got %d", len(spec.Phrases))
	}
	if !reflect.DeepEqual(spec.Phrases[0], []string{"token", "analyz"}) {
		t.Fatalf("unexpected phrase tokens: %v", spec.Phrases[0])
	}
}
