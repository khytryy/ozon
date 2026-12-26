package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/spf13/cobra"
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Clean the project",
	Args:  cobra.NoArgs,

	Run: func(cmd *cobra.Command, args []string) {
		err := os.RemoveAll(".ozon")
		if err != nil {
			fmt.Printf("ozon: error deleting .ozon: %v\n", err)
			os.Exit(1)
		}

		err = os.RemoveAll("build")
		if err != nil {
			fmt.Printf("ozon: error deleting build: %v\n", err)
			os.Exit(1)
		}

		err = os.Remove("compile_commands.json")
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			fmt.Printf("ozon: error deleting compile_commands.json: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(cleanCmd)
}
