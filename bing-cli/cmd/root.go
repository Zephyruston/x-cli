package cmd

import (
	"os"
	"strings"

	"github.com/spf13/cobra"

	"bing-cli/bing"
	"bing-cli/browser"
	"bing-cli/output"
)

var rootCmd = &cobra.Command{
	Use:   "bing-cli",
	Short: "Bing Search CLI backed by the kimi-webbridge browser daemon",
	Long: `bing-cli automates Bing Search by running inside the user's real browser
session via kimi-webbridge (http://127.0.0.1:10086). All commands emit JSON on
stdout: {"ok":true,"data":...} on success, {"ok":false,"error":{...}} on failure.
Every command exits non-zero on failure.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	searchCmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search Bing and return structured results",
		Long: `Navigates to bing.com and extracts the organic result list.

Examples:
  bing-cli search "claude code"
  bing-cli search "英格兰 阿根廷 世界杯" --limit 5
`,
		Args: cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			query := strings.Join(args, " ")
			limit, _ := cmd.Flags().GetInt("limit")

			client := browser.NewClient("bing-cli")

			st, err := client.Status()
			if err != nil {
				output.Error("daemon_unreachable", err.Error())
				os.Exit(1)
			}
			if !st.Running {
				output.Error("daemon_not_running", "kimi-webbridge daemon is not running (open the Kimi Desktop App)")
				os.Exit(1)
			}
			if !st.ExtensionConnected {
				output.Error("extension_not_connected", "Chrome WebBridge extension is not connected (see https://www.kimi.com/features/webbridge)")
				os.Exit(1)
			}

			results, err := bing.Search(client, query, limit)
			if err != nil {
				output.Error("search_failed", err.Error())
				os.Exit(1)
			}
			if len(results) == 0 {
				output.Error("no_results", "bing returned no parseable results (selectors may have drifted)")
				os.Exit(1)
			}

			output.Success(map[string]any{
				"query":   query,
				"count":   len(results),
				"results": results,
			})
		},
	}
	searchCmd.Flags().IntP("limit", "n", 10, "max results to return")
	searchCmd.SilenceUsage = true
	searchCmd.SilenceErrors = true
	rootCmd.AddCommand(searchCmd)
}
