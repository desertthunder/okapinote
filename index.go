package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type DocumentDTO struct {
	ID     int            `json:"id"`
	Path   string         `json:"path"`
	Terms  []string       `json:"terms"`
	Tokens map[string]int `json:"tokens"`
	Length int            `json:"length"`
}

type CorpusDTO struct {
	Docs   []DocumentDTO  `json:"docs"`
	DF     map[string]int `json:"df"`
	N      int            `json:"n"`
	AvgLen float64        `json:"avg_len"`
}

func defaultIndexPath(root string) string {
	return filepath.Join(root, ".okapinote", "index.json")
}

func SaveCorpus(path string, corpus *Corpus) (string, error) {
	if corpus == nil {
		return "", fmt.Errorf("cannot save nil corpus")
	}
	if path == "" {
		return "", fmt.Errorf("index path cannot be empty")
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}

	dto := CorpusDTO{
		Docs:   make([]DocumentDTO, len(corpus.Docs)),
		DF:     corpus.DF,
		N:      corpus.N,
		AvgLen: corpus.AvgLen,
	}

	for i, doc := range corpus.Docs {
		dto.Docs[i] = DocumentDTO(doc)
	}

	data, err := json.MarshalIndent(dto, "", "  ")
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func LoadCorpus(path string) (*Corpus, error) {
	if path == "" {
		return nil, fmt.Errorf("index path cannot be empty")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var dto CorpusDTO
	if err := json.Unmarshal(data, &dto); err != nil {
		return nil, err
	}

	docs := make([]Document, len(dto.Docs))
	for i, d := range dto.Docs {
		docs[i] = Document(d)
	}

	return &Corpus{
		Docs:   docs,
		DF:     dto.DF,
		N:      dto.N,
		AvgLen: dto.AvgLen,
	}, nil
}
