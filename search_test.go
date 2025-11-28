package main

import "testing"

func TestFilterByPhrases(t *testing.T) {
	docWithPhrase := Document{
		Path:  "doc1.md",
		Terms: []string{"information", "retrieval", "system"},
	}
	docWithout := Document{
		Path:  "doc2.md",
		Terms: []string{"information", "system"},
	}
	results := []Result{
		{Doc: docWithPhrase, Score: 1.0},
		{Doc: docWithout, Score: 0.5},
	}

	filtered := filterByPhrases(results, [][]string{{"information", "retrieval"}})
	if len(filtered) != 1 || filtered[0].Doc.Path != "doc1.md" {
		t.Fatalf("filterByPhrases returned %v", filtered)
	}

	unfiltered := filterByPhrases(results, nil)
	if len(unfiltered) != 2 {
		t.Fatalf("expected unfiltered results to keep length, got %d", len(unfiltered))
	}
}
