package main

type Document struct {
	ID     int
	Path   string
	Terms  []string
	Tokens map[string]int
	Length int
}

type Corpus struct {
	Docs   []Document
	DF     map[string]int
	N      int
	AvgLen float64
}
