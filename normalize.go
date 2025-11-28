package main

import "strings"

var lemmaOverrides = map[string]string{
	"wolves":   "wolf",
	"children": "child",
	"mice":     "mouse",
	"men":      "man",
	"women":    "woman",
	"geese":    "goose",
	"feet":     "foot",
	"teeth":    "tooth",
	"ran":      "run",
	"running":  "run",
	"ate":      "eat",
	"eaten":    "eat",
	"better":   "good",
	"best":     "good",
	"worse":    "bad",
	"worst":    "bad",
}

func lemmatize(word string) string {
	lower := strings.ToLower(word)
	if lemma, ok := lemmaOverrides[lower]; ok {
		return lemma
	}
	return lower
}
