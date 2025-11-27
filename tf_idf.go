package main

import (
	"math"
	"sort"
)

type Result struct {
	Doc   Document
	Score float64
}

func (c *Corpus) IDF(term string) float64 {
	if c == nil || c.N == 0 {
		return 0
	}
	df := c.DF[term]
	if df <= 0 {
		return 0
	}
	return math.Log(float64(c.N) / float64(df))
}

func tf(freq int) float64 {
	if freq <= 0 {
		return 0
	}
	return 1 + math.Log(float64(freq))
}

func SearchTFIDF(c *Corpus, queryTerms []string) []Result {
	if c == nil || len(queryTerms) == 0 {
		return nil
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
			score += tf(freq) * c.IDF(term)
		}
		if score > 0 {
			results = append(results, Result{
				Doc:   doc,
				Score: score,
			})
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

func uniqueTerms(terms []string) []string {
	seen := make(map[string]struct{}, len(terms))
	unique := make([]string, 0, len(terms))
	for _, term := range terms {
		if _, ok := seen[term]; ok {
			continue
		}
		seen[term] = struct{}{}
		unique = append(unique, term)
	}
	return unique
}
