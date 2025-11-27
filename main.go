package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/fang"
	"github.com/spf13/cobra"
)

func main() {
	if err := fang.Execute(context.Background(), newRootCommand()); err != nil {
		Errorln("%v", err)
		os.Exit(1)
	}
}

func newRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "okapinote",
		Short: "Search Markdown notes with Okapi-inspired ranking.",
	}

	cmd.AddCommand(
		newIndexCommand(),
		newSearchCommand(),
		newExplainCommand(),
	)

	return cmd
}

func newIndexCommand() *cobra.Command {
	var indexPath string
	cmd := &cobra.Command{
		Use:   "index <dir>",
		Short: "Index Markdown notes under a directory.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := args[0]
			if _, err := os.Stat(root); err != nil {
				return err
			}
			Titleln("Indexing %s", root)

			corpus, err := BuildCorpus(root)
			if err != nil {
				return err
			}

			path := indexPath
			if path == "" {
				path = defaultIndexPath(root)
			} else if !filepath.IsAbs(path) {
				path = filepath.Join(root, path)
			}

			saved, err := SaveCorpus(path, corpus)
			if err != nil {
				return err
			}

			Successln("Indexed %d documents", corpus.N)
			Infopln("Vocabulary size: %d tokens", len(corpus.DF))
			Infopln("Average document length: %.2f tokens", corpus.AvgLen)
			Infopln("Index saved to %s", saved)
			return nil
		},
	}

	cmd.Flags().StringVar(&indexPath, "index", "", "Path to write the index (default .okapinote/index.json under root)")
	return cmd
}

func newSearchCommand() *cobra.Command {
	var indexPath string
	var method string
	var limit int

	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search indexed notes using TF-IDF or BM25 scoring.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]
			tokens := Tokenize(query)

			if len(tokens) == 0 {
				Warningln("No searchable tokens found in query.")
				return nil
			}

			path := indexPath
			if path == "" {
				root, err := os.Getwd()
				if err != nil {
					return err
				}
				path = defaultIndexPath(root)
			}

			corpus, err := LoadCorpus(path)
			if err != nil {
				return err
			}

			switch strings.ToLower(method) {
			case "", "tfidf":
				results := limitResults(SearchTFIDF(corpus, tokens), limit)
				if len(results) == 0 {
					Warningln("No results found for the provided query.")
					return nil
				}
				renderSingleResults("TF-IDF", results)
			case "bm25":
				results := limitResults(SearchBM25(corpus, tokens, DefaultBM25Params), limit)
				if len(results) == 0 {
					Warningln("No results found for the provided query.")
					return nil
				}
				renderSingleResults("BM25", results)
			case "both":
				tfidf := limitResults(SearchTFIDF(corpus, tokens), limit)
				bm25 := limitResults(SearchBM25(corpus, tokens, DefaultBM25Params), limit)
				if len(tfidf) == 0 && len(bm25) == 0 {
					Warningln("No results found for the provided query.")
					return nil
				}
				renderDualResults(tfidf, bm25)
			default:
				return fmt.Errorf("unknown method %q (expected tfidf, bm25, or both)", method)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&indexPath, "index", "", "Path to a saved index (default .okapinote/index.json under CWD)")
	cmd.Flags().StringVar(&method, "method", "tfidf", "Scoring method: tfidf, bm25, or both")
	cmd.Flags().IntVar(&limit, "limit", 10, "Maximum number of results to return (<=0 for all)")
	return cmd
}

func newExplainCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "explain <path> <query>",
		Short: "Explain scoring for a note (coming soon).",
		Args:  cobra.MatchAll(cobra.ExactArgs(2)),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := args[0]
			query := args[1]

			Infopln("Explain mode for %s", path)
			Infopln("Query: %q", query)
			Warningln("Explain scoring is not implemented yet.")
			return nil
		},
	}
}

func limitResults(results []Result, limit int) []Result {
	if limit <= 0 || len(results) <= limit {
		return results
	}
	return results[:limit]
}

func renderSingleResults(label string, results []Result) {
	Titleln("Results (%s)", label)
	for i, res := range results {
		Headerln("%d. %s", i+1, res.Doc.Path)
		Infopln("Score: %.5f", res.Score)
	}
}

func renderDualResults(tfidf, bm25 []Result) {
	Titleln("Results (TF-IDF vs BM25)")
	header := fmt.Sprintf("%-4s %-40s %-10s | %-4s %-40s %-10s", "#", "TF-IDF Doc", "Score", "#", "BM25 Doc", "Score")
	Headerln("%s", header)

	maxRows := len(tfidf)
	if len(bm25) > maxRows {
		maxRows = len(bm25)
	}

	for i := 0; i < maxRows; i++ {
		leftRank, leftDoc, leftScore := "-", "-", "-"
		rightRank, rightDoc, rightScore := "-", "-", "-"

		if i < len(tfidf) {
			leftRank = fmt.Sprintf("%d", i+1)
			leftDoc = shortenPath(tfidf[i].Doc.Path, 40)
			leftScore = fmt.Sprintf("%.5f", tfidf[i].Score)
		}
		if i < len(bm25) {
			rightRank = fmt.Sprintf("%d", i+1)
			rightDoc = shortenPath(bm25[i].Doc.Path, 40)
			rightScore = fmt.Sprintf("%.5f", bm25[i].Score)
		}

		Infopln("%-4s %-40s %-10s | %-4s %-40s %-10s", leftRank, leftDoc, leftScore, rightRank, rightDoc, rightScore)
	}
}

func shortenPath(path string, width int) string {
	if len(path) <= width {
		return path
	}
	if width <= 3 {
		return path[:width]
	}
	return "..." + path[len(path)-(width-3):]
}
