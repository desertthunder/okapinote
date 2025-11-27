package main

import (
	"context"
	"os"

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
	return &cobra.Command{
		Use:   "index <dir>",
		Short: "Index Markdown notes under a directory.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := args[0]
			Titleln("Indexing %s", root)

			corpus, err := BuildCorpus(root)
			if err != nil {
				return err
			}

			Successln("Indexed %d documents", corpus.N)
			Infopln("Vocabulary size: %d tokens", len(corpus.DF))
			Infopln("Average document length: %.2f tokens", corpus.AvgLen)
			return nil
		},
	}
}

func newSearchCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search indexed notes (tokenization preview for now).",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]
			tokens := Tokenize(query)

			if len(tokens) == 0 {
				Warningln("No searchable tokens found in query.")
				return nil
			}

			Titleln("Query tokens")
			for i, token := range tokens {
				Infopln("%d. %s", i+1, token)
			}

			Warningln("Full search ranking is not implemented yet.")
			return nil
		},
	}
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
