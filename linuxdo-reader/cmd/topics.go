package cmd

import (
	"fmt"

	"github.com/cl/linuxdo-reader/internal/fetch"
	"github.com/cl/linuxdo-reader/internal/output"
	"github.com/spf13/cobra"
)

var (
	topicsFormat  string
	topicsOutFile string
	topicsLimit   int
)

var topicsCmd = &cobra.Command{
	Use:   "topics <category-url>",
	Short: "List topics in a forum category",
	Long:  `Fetch the topic list from a linux.do forum category page (e.g. https://linux.do/c/welfare/36) and output as JSON or Markdown table.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runTopics,
}

func init() {
	rootCmd.AddCommand(topicsCmd)
	topicsCmd.Flags().StringVarP(&topicsFormat, "format", "f", "json", "output format: json | markdown")
	topicsCmd.Flags().StringVarP(&topicsOutFile, "output", "o", "", "output file (default: stdout)")
	topicsCmd.Flags().IntVarP(&topicsLimit, "limit", "n", 0, "max topics to return (0 = all)")
}

func runTopics(cmd *cobra.Command, args []string) error {
	categoryURL := args[0]

	switch topicsFormat {
	case "json", "markdown":
		// ok
	default:
		return fmt.Errorf("invalid format %q: must be json or markdown", topicsFormat)
	}

	reader := fetch.NewReader()
	ctx := cmd.Context()

	items, err := reader.FetchTopicList(ctx, categoryURL)
	if err != nil {
		return fmt.Errorf("fetch topic list: %w", err)
	}

	if topicsLimit > 0 && topicsLimit < len(items) {
		items = items[:topicsLimit]
	}

	var w output.Writer
	if topicsOutFile != "" {
		fw, err := output.NewFileWriter(topicsOutFile)
		if err != nil {
			return fmt.Errorf("create output file: %w", err)
		}
		defer fw.Close()
		w = fw
	} else {
		w = output.NewStdoutWriter()
	}

	switch topicsFormat {
	case "json":
		return output.FormatTopicsJSON(items, categoryURL, w)
	case "markdown":
		return output.FormatTopicsMarkdown(items, categoryURL, w)
	}
	return nil
}
