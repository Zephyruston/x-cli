package cmd

import (
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return err
	})
}
