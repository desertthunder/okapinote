package main

type searchResultPayload struct {
	Rank  int     `json:"rank"`
	Path  string  `json:"path"`
	Score float64 `json:"score"`
}

type searchResponsePayload struct {
	Method string                `json:"method,omitempty"`
	Result []searchResultPayload `json:"results,omitempty"`
	TFIDF  []searchResultPayload `json:"tfidf,omitempty"`
	BM25   []searchResultPayload `json:"bm25,omitempty"`
	Error  string                `json:"error,omitempty"`
}

func toSearchPayload(results []Result) []searchResultPayload {
	payload := make([]searchResultPayload, len(results))
	for i, res := range results {
		payload[i] = searchResultPayload{
			Rank:  i + 1,
			Path:  res.Doc.Path,
			Score: res.Score,
		}
	}
	return payload
}

func filterByPhrases(results []Result, phrases [][]string) []Result {
	if len(phrases) == 0 {
		return results
	}
	filtered := make([]Result, 0, len(results))
	for _, res := range results {
		if docHasAllPhrases(res.Doc, phrases) {
			filtered = append(filtered, res)
		}
	}
	return filtered
}

func docHasAllPhrases(doc Document, phrases [][]string) bool {
	for _, phrase := range phrases {
		if len(phrase) == 0 {
			continue
		}
		if !containsPhrase(doc.Terms, phrase) {
			return false
		}
	}
	return true
}

func containsPhrase(terms []string, phrase []string) bool {
	if len(phrase) == 0 {
		return true
	}
	if len(terms) < len(phrase) {
		return false
	}
	for i := 0; i <= len(terms)-len(phrase); i++ {
		match := true
		for j := range phrase {
			if terms[i+j] != phrase[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
