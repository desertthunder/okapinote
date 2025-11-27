package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
	nethtml "golang.org/x/net/html"
)

var (
	markdownExtensions = map[string]struct{}{".md": {}, ".markdown": {}}
	tokenPattern       = regexp.MustCompile(`[a-z0-9]+`)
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
	lower := strings.ToLower(input)
	matches := tokenPattern.FindAllString(lower, -1)
	if len(matches) == 0 {
		return nil
	}

	tokens := make([]string, 0, len(matches))
	for _, token := range matches {
		if _, stop := stopwords[token]; stop {
			continue
		}
		tokens = append(tokens, token)
	}
	return tokens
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
