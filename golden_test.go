package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestGoldenIndexCorpus1(t *testing.T) {
	corpus := buildTestCorpus(t)
	tmp := filepath.Join(t.TempDir(), "index.json")
	if _, err := SaveCorpus(tmp, corpus); err != nil {
		t.Fatalf("SaveCorpus error: %v", err)
	}

	got, err := readCorpusDTO(tmp)
	if err != nil {
		t.Fatalf("read generated index: %v", err)
	}
	want, err := readCorpusDTO(filepath.Join("fixtures", "golden", "index_corpus1.json"))
	if err != nil {
		t.Fatalf("read golden index: %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("corpus DTO mismatch\n got: %+v\nwant: %+v", got, want)
	}
}

func TestGoldenSearchInformationRetrieval(t *testing.T) {
	corpus := buildTestCorpus(t)
	query := Tokenize("information retrieval")
	resp := searchResponsePayload{
		Method: "both",
		TFIDF:  toSearchPayload(SearchTFIDF(corpus, query)),
		BM25:   toSearchPayload(SearchBM25(corpus, query, DefaultBM25Params)),
	}

	got := resp
	want, err := readSearchPayload(filepath.Join("fixtures", "golden", "search_information_retrieval.json"))
	if err != nil {
		t.Fatalf("read golden search: %v", err)
	}

	if !reflect.DeepEqual(got, *want) {
		t.Fatalf("search payload mismatch\n got: %+v\nwant: %+v", got, *want)
	}
}

func readCorpusDTO(path string) (*CorpusDTO, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var dto CorpusDTO
	if err := json.Unmarshal(data, &dto); err != nil {
		return nil, err
	}
	return &dto, nil
}

func readSearchPayload(path string) (*searchResponsePayload, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var payload searchResponsePayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}
