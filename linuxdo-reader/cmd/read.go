package cmd

import (
	"fmt"
	"os"

	"github.com/cl/linuxdo-reader/internal/fetch"
	"github.com/cl/linuxdo-reader/internal/model"
	"github.com/cl/linuxdo-reader/internal/output"
	"github.com/spf13/cobra"
)

var (
	format       string
	outFile      string
	firstPost    bool
	authorFilter string
	opOnly       bool
)

var rootCmd = &cobra.Command{
	Use:   "linuxdo-reader",
	Short: "Read linux.do forum topics without login",
	Long:  `linuxdo-reader fetches forum posts from linux.do via WebBridge. No login required.`,
}

var readCmd = &cobra.Command{
	Use:   "read <url>",
	Short: "Fetch and output a forum topic",
	Long:  `Read a linux.do forum topic and output posts in JSON or Markdown format. No login required.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runRead,
}

func init() {
	rootCmd.AddCommand(readCmd)
	readCmd.Flags().StringVarP(&format, "format", "f", "json", "output format: json | markdown")
	readCmd.Flags().StringVarP(&outFile, "output", "o", "", "output file (default: stdout)")
	readCmd.Flags().BoolVarP(&firstPost, "first-post", "1", false, "only fetch the first post (OP's original content, no replies)")
	readCmd.Flags().StringVarP(&authorFilter, "author", "a", "", "only fetch posts by this user")
	readCmd.Flags().BoolVarP(&opOnly, "op-only", "", false, "only fetch posts by the original author (same as --author <OP username>)")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func runRead(cmd *cobra.Command, args []string) error {
	url := args[0]

	switch format {
	case "json", "markdown":
		// ok
	default:
		return fmt.Errorf("invalid format %q: must be json or markdown", format)
	}

	reader := fetch.NewReader()
	ctx := cmd.Context()

	opts := model.ReadOptions{
		FirstPostOnly: firstPost,
		Author:        authorFilter,
	}

	// --op-only: fetch the topic metadata first to get the OP's username
	if opOnly {
		meta, err := reader.FetchTopicMeta(ctx, url)
		if err != nil {
			return fmt.Errorf("fetch topic meta: %w", err)
		}
		opts.Author = meta.Author
	}

	topic, err := reader.Read(ctx, url, opts)
	if err != nil {
		return fmt.Errorf("read topic: %w", err)
	}

	var w output.Writer
	if outFile != "" {
		fw, err := output.NewFileWriter(outFile)
		if err != nil {
			return fmt.Errorf("create output file: %w", err)
		}
		defer fw.Close()
		w = fw
	} else {
		w = output.NewStdoutWriter()
	}

	switch format {
	case "json":
		return output.FormatJSON(topic, w)
	case "markdown":
		return output.FormatMarkdown(topic, w)
	}
	return nil
}
