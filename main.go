package main

import (
	"context"
	"encoding/json"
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
		Long:  "Okapinote indexes Markdown directories and lets you search using TF-IDF or BM25 scoring.",
		Example: strings.TrimSpace(`
  okapinote index notes/
  okapinote search "information retrieval"
  okapinote explain notes/doc1.md "bm25 ranking"`),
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
				cwd, err := os.Getwd()
				if err != nil {
					return err
				}
				path = filepath.Join(cwd, path)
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

	cmd.Flags().StringVar(&indexPath, "index", "", "Path to write the index (default .mdsearch/index.json under root)")
	return cmd
}

func newSearchCommand() *cobra.Command {
	var indexPath string
	var method string
	var limit int
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search indexed notes using TF-IDF or BM25 scoring.",
		Long:  "Queries the saved index and ranks documents using TF-IDF, BM25, or both methods.",
		Example: strings.TrimSpace(`
  okapinote search "knowledge graph" --index notes/.mdsearch/index.json
  okapinote search "ranking function" --method bm25 --json`),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]
			spec := ParseQuery(query)
			tokens := spec.Terms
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

			methodKey := strings.ToLower(method)
			switch methodKey {
			case "", "tfidf":
				results := filterByPhrases(SearchTFIDF(corpus, tokens), spec.Phrases)
				results = limitResults(results, limit)
				if len(results) == 0 {
					Warningln("No results found for the provided query.")
					return nil
				}
				if jsonOutput {
					return encodeSearchJSON(searchResponsePayload{
						Method: "tfidf",
						Result: toSearchPayload(results),
					})
				}
				renderSingleResults("TF-IDF", results)
			case "bm25":
				results := filterByPhrases(SearchBM25(corpus, tokens, DefaultBM25Params), spec.Phrases)
				results = limitResults(results, limit)
				if len(results) == 0 {
					Warningln("No results found for the provided query.")
					return nil
				}
				if jsonOutput {
					return encodeSearchJSON(searchResponsePayload{
						Method: "bm25",
						Result: toSearchPayload(results),
					})
				}
				renderSingleResults("BM25", results)
			case "both":
				tfidf := filterByPhrases(SearchTFIDF(corpus, tokens), spec.Phrases)
				bm25 := filterByPhrases(SearchBM25(corpus, tokens, DefaultBM25Params), spec.Phrases)
				tfidf = limitResults(tfidf, limit)
				bm25 = limitResults(bm25, limit)
				if len(tfidf) == 0 && len(bm25) == 0 {
					Warningln("No results found for the provided query.")
					return nil
				}
				if jsonOutput {
					return encodeSearchJSON(searchResponsePayload{
						Method: "both",
						TFIDF:  toSearchPayload(tfidf),
						BM25:   toSearchPayload(bm25),
					})
				}
				renderDualResults(tfidf, bm25)
			default:
				return fmt.Errorf("unknown method %q (expected tfidf, bm25, or both)", method)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&indexPath, "index", "", "Path to a saved index (default .mdsearch/index.json under CWD)")
	cmd.Flags().StringVar(&method, "method", "tfidf", "Scoring method: tfidf, bm25, or both")
	cmd.Flags().IntVar(&limit, "limit", 10, "Maximum number of results to return (<=0 for all)")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Emit search results as JSON")
	return cmd
}

func newExplainCommand() *cobra.Command {
	var indexPath string
	cmd := &cobra.Command{
		Use:   "explain <path> <query>",
		Short: "Explain TF-IDF and BM25 contributions for a document.",
		Long:  "Looks up a document in the index and reports per-term TF-IDF and BM25 contributions.",
		Example: strings.TrimSpace(`
  okapinote explain doc1.md "information retrieval" --index notes/.mdsearch/index.json`),
		Args: cobra.MatchAll(cobra.ExactArgs(2)),
		RunE: func(cmd *cobra.Command, args []string) error {
			docPath := filepath.Clean(args[0])
			query := args[1]
			spec := ParseQuery(query)
			if len(spec.Terms) == 0 {
				return fmt.Errorf("query must contain at least one searchable term")
			}

			indexFile := indexPath
			if indexFile == "" {
				root, err := os.Getwd()
				if err != nil {
					return err
				}
				indexFile = defaultIndexPath(root)
			}

			corpus, err := LoadCorpus(indexFile)
			if err != nil {
				return err
			}

			doc, ok := findDocument(corpus, docPath)
			if !ok {
				return fmt.Errorf("document %s not found in index", docPath)
			}

			rows := buildExplainRows(corpus, doc, spec.Terms, DefaultBM25Params)
			renderExplain(doc, rows)

			if len(spec.Phrases) > 0 {
				if docHasAllPhrases(doc, spec.Phrases) {
					Successln("All phrase constraints satisfied.")
				} else {
					Warningln("Document is missing one or more query phrases.")
				}
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&indexPath, "index", "", "Path to a saved index (default .mdsearch/index.json under CWD)")
	return cmd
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

func encodeSearchJSON(payload searchResponsePayload) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}

func findDocument(c *Corpus, target string) (Document, bool) {
	cleanTarget := filepath.Clean(target)
	for _, doc := range c.Docs {
		if filepath.Clean(doc.Path) == cleanTarget || filepath.Base(doc.Path) == filepath.Base(cleanTarget) {
			return doc, true
		}
	}
	return Document{}, false
}

type explainRow struct {
	Term      string
	TF        int
	IDF       float64
	TFIDF     float64
	BM25IDF   float64
	BM25Score float64
}

func buildExplainRows(c *Corpus, doc Document, queryTerms []string, params BM25Params) []explainRow {
	avgLen := c.AvgLen
	if avgLen == 0 {
		avgLen = 1
	}
	rows := make([]explainRow, 0, len(queryTerms))
	seen := make(map[string]struct{}, len(queryTerms))

	for _, term := range queryTerms {
		if _, ok := seen[term]; ok {
			continue
		}
		seen[term] = struct{}{}
		freq := doc.Tokens[term]
		idf := c.IDF(term)
		tfidf := tf(freq) * idf
		bm25IDF := c.BM25IDF(term)
		bm25Score := bm25TermContribution(freq, doc.Length, avgLen, bm25IDF, params)
		rows = append(rows, explainRow{
			Term:      term,
			TF:        freq,
			IDF:       idf,
			TFIDF:     tfidf,
			BM25IDF:   bm25IDF,
			BM25Score: bm25Score,
		})
	}

	return rows
}

func renderExplain(doc Document, rows []explainRow) {
	if len(rows) == 0 {
		Warningln("No overlapping terms between query and document.")
		return
	}

	Titleln("Explain: %s", doc.Path)
	Infopln("Document length: %d tokens", doc.Length)

	header := fmt.Sprintf("%-12s %-4s %-10s %-12s %-10s %-12s", "Term", "TF", "IDF", "TF-IDF", "BM25 IDF", "BM25")
	Headerln("%s", header)

	totalTFIDF := 0.0
	totalBM25 := 0.0
	for _, row := range rows {
		Infopln("%-12s %-4d %-10.4f %-12.4f %-10.4f %-12.4f", row.Term, row.TF, row.IDF, row.TFIDF, row.BM25IDF, row.BM25Score)
		totalTFIDF += row.TFIDF
		totalBM25 += row.BM25Score
	}

	Successln("Total TF-IDF: %.4f", totalTFIDF)
	Successln("Total BM25: %.4f", totalBM25)
}
