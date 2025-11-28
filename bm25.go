package main

import (
	"math"
	"sort"
)

type BM25Params struct {
	K1 float64
	B  float64
}

var DefaultBM25Params = BM25Params{
	K1: 1.5,
	B:  0.75,
}

func (c *Corpus) BM25IDF(term string) float64 {
	if c == nil || c.N == 0 {
		return 0
	}
	df := c.DF[term]
	return math.Log((float64(c.N)-float64(df)+0.5)/(float64(df)+0.5) + 1.0)
}

func SearchBM25(c *Corpus, queryTerms []string, params BM25Params) []Result {
	if c == nil || len(queryTerms) == 0 {
		return nil
	}

	if params.K1 == 0 && params.B == 0 {
		params = DefaultBM25Params
	}

	avgLen := c.AvgLen
	if avgLen == 0 {
		avgLen = 1
	}

	unique := uniqueTerms(queryTerms)
	results := make([]Result, 0, len(c.Docs))
	for _, doc := range c.Docs {
		score := 0.0
		for _, term := range unique {
			freq := doc.Tokens[term]
			if freq <= 0 {
				continue
			}
			idf := c.BM25IDF(term)
			score += bm25TermContribution(freq, doc.Length, avgLen, idf, params)
		}
		if score > 0 {
			results = append(results, Result{Doc: doc, Score: score})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].Doc.Path < results[j].Doc.Path
		}
		return results[i].Score > results[j].Score
	})

	return results
}

func bm25TermContribution(freq int, docLen int, avgLen float64, idf float64, params BM25Params) float64 {
	if freq <= 0 || docLen <= 0 || avgLen <= 0 {
		return 0
	}
	numerator := float64(freq) * (params.K1 + 1)
	denominator := float64(freq) + params.K1*(1-params.B+params.B*(float64(docLen)/avgLen))
	return idf * (numerator / denominator)
}
