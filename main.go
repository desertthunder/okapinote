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
		Short: "Search indexed notes using TF-IDF scoring.",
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

			var results []Result
			switch strings.ToLower(method) {
			case "tfidf":
				results = SearchTFIDF(corpus, tokens)
			default:
				return fmt.Errorf("unknown method %q, only tfidf is supported", method)
			}

			if len(results) == 0 {
				Warningln("No results found for the provided query.")
				return nil
			}

			if limit > 0 && len(results) > limit {
				results = results[:limit]
			}

			Titleln("Results (%s)", strings.ToUpper(method))
			for i, res := range results {
				Headerln("%d. %s", i+1, res.Doc.Path)
				Infopln("Score: %.5f", res.Score)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&indexPath, "index", "", "Path to a saved index (default .okapinote/index.json under CWD)")
	cmd.Flags().StringVar(&method, "method", "tfidf", "Scoring method to use (tfidf)")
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
