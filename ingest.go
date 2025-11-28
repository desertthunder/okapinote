package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/reiver/go-porterstemmer"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
	nethtml "golang.org/x/net/html"
)

var (
	markdownExtensions = map[string]struct{}{".md": {}, ".markdown": {}}
	markdownRenderer   = goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithRendererOptions(
			html.WithHardWraps(),
			html.WithUnsafe(),
		),
	)
)

func CollectMarkdownFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if _, ok := markdownExtensions[strings.ToLower(filepath.Ext(d.Name()))]; ok {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("no Markdown files found under %s", root)
	}
	return files, nil
}

func MarkdownToText(content []byte) (string, error) {
	var buf bytes.Buffer
	if err := markdownRenderer.Convert(content, &buf); err != nil {
		return "", err
	}
	return stripHTML(buf.Bytes()), nil
}

func Tokenize(input string) []string {
	if input == "" {
		return nil
	}

	runes := []rune(input)
	tokens := make([]string, 0, len(runes)/4)
	var buf strings.Builder

	flush := func() {
		if buf.Len() == 0 {
			return
		}
		word := buf.String()
		buf.Reset()
		word = strings.ToLower(word)
		word = lemmatize(word)
		stem := porterstemmer.StemString(word)
		if _, stop := stopwords[stem]; stop {
			return
		}
		tokens = append(tokens, stem)
	}

	for i := 0; i < len(runes); i++ {
		r := unicode.ToLower(runes[i])
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			buf.WriteRune(r)
		case isLinkingApostrophe(r) && buf.Len() > 0 && hasNextAlphaNum(runes, i+1):
			continue
		default:
			flush()
		}
	}
	flush()

	if len(tokens) == 0 {
		return nil
	}
	return tokens
}

func isLinkingApostrophe(r rune) bool {
	return r == '\'' || r == '’'
}

func hasNextAlphaNum(runes []rune, nextIdx int) bool {
	if nextIdx >= len(runes) {
		return false
	}
	r := unicode.ToLower(runes[nextIdx])
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func BuildCorpus(root string) (*Corpus, error) {
	files, err := CollectMarkdownFiles(root)
	if err != nil {
		return nil, err
	}

	docs := make([]Document, 0, len(files))
	df := make(map[string]int)
	totalLength := 0

	for _, path := range files {
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil, readErr
		}

		text, convertErr := MarkdownToText(raw)
		if convertErr != nil {
			return nil, convertErr
		}

		tokens := Tokenize(text)
		if len(tokens) == 0 {
			continue
		}
		tokenCounts := make(map[string]int)
		for _, token := range tokens {
			tokenCounts[token]++
		}

		for token := range tokenCounts {
			df[token]++
		}

		docPath := relativePath(root, path)
		doc := Document{
			ID:     len(docs),
			Path:   docPath,
			Terms:  append([]string(nil), tokens...),
			Tokens: tokenCounts,
			Length: len(tokens),
		}
		docs = append(docs, doc)
		totalLength += len(tokens)
	}

	if len(docs) == 0 {
		return nil, fmt.Errorf("no tokenized documents found under %s", root)
	}

	avgLen := 0.0
	if totalLength > 0 {
		avgLen = float64(totalLength) / float64(len(docs))
	}

	return &Corpus{
		Docs:   docs,
		DF:     df,
		N:      len(docs),
		AvgLen: avgLen,
	}, nil
}

func relativePath(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return rel
}

func stripHTML(src []byte) string {
	node, err := nethtml.Parse(bytes.NewReader(src))
	if err != nil {
		return string(src)
	}
	var b strings.Builder
	var walk func(*nethtml.Node)
	walk = func(n *nethtml.Node) {
		if n.Type == nethtml.TextNode {
			text := strings.TrimSpace(n.Data)
			if text != "" {
				if b.Len() > 0 {
					b.WriteByte(' ')
				}
				b.WriteString(text)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(node)
	return b.String()
}
