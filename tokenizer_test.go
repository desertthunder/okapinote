package main

import (
	"reflect"
	"testing"
)

func TestTokenizeBasic(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "lowercases and splits punctuation",
			input: "Hello, HELLO world!",
			want:  []string{"hello", "hello", "world"},
		},
		{
			name:  "filters stopwords",
			input: "The quick brown fox jumps",
			want:  []string{"quick", "brown", "fox", "jump"},
		},
		{
			name:  "handles numbers",
			input: "BM25 beats tf-idf in 2 cases",
			want:  []string{"bm25", "beat", "tf", "idf", "2", "case"},
		},
		{
			name:  "handles apostrophes",
			input: "Rock'n'Roll isn't dead",
			want:  []string{"rocknrol", "isnt", "dead"},
		},
		{
			name:  "supports unicode letters",
			input: "naïve Café Résumé",
			want:  []string{"naïv", "café", "résumé"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Tokenize(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Tokenize(%q)=%v want %v", tt.input, got, tt.want)
			}
		})
	}
}
