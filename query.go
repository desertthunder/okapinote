package main

import "strings"

type QuerySpec struct {
	Terms   []string
	Phrases [][]string
}

func ParseQuery(input string) QuerySpec {
	var spec QuerySpec
	if strings.TrimSpace(input) == "" {
		return spec
	}

	var segment strings.Builder
	inQuotes := false

	flushPlain := func() {
		if segment.Len() == 0 {
			return
		}
		tokens := Tokenize(segment.String())
		if len(tokens) == 0 {
			segment.Reset()
			return
		}
		spec.Terms = append(spec.Terms, tokens...)
		segment.Reset()
	}

	flushPhrase := func() {
		if segment.Len() == 0 {
			return
		}
		tokens := Tokenize(segment.String())
		if len(tokens) == 0 {
			segment.Reset()
			return
		}
		spec.Terms = append(spec.Terms, tokens...)
		spec.Phrases = append(spec.Phrases, tokens)
		segment.Reset()
	}

	for _, r := range input {
		if r == '"' {
			if inQuotes {
				flushPhrase()
			} else {
				flushPlain()
			}
			inQuotes = !inQuotes
			continue
		}
		segment.WriteRune(r)
	}

	if inQuotes {
		flushPhrase()
	} else {
		flushPlain()
	}

	return spec
}
