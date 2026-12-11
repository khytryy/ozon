package cmd

import (
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Clean the project",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		err := os.RemoveAll(filepath.Join(args[0], ".ozon"))
		if err != nil {
			return err
		}

		err = os.RemoveAll(filepath.Join(args[0], "build"))
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(cleanCmd)
}
