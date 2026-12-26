package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init [name]",
	Short: "Create an empty ozon project",
	Args:  cobra.RangeArgs(0, 1),

	RunE: func(cmd *cobra.Command, args []string) error {
		var name string
		if len(args) != 1 {
			name = "foo"
		} else {
			name = args[0]
		}

		err := os.MkdirAll("src", 0777)
		if err != nil {
			return err
		}

		main := `#include <stdio.h>

int main() {
	printf("Hello, world!");
	return 0;
}

`
		err = os.WriteFile(filepath.Join("src", "main.c"), []byte(main), 0644)
		if err != nil {
			return err
		}

		err = os.MkdirAll("include", 0777)
		if err != nil {
			return err
		}

		ozonBuild := `local executable = ozon.executable{
    name      = "%s",
    sources   = ozon.add_source_dir("src"),
    includes  = { "include" }
}

ozon.add_step(executable)
`
		formatted := fmt.Sprintf(ozonBuild, name)
		err = os.WriteFile("ozon_build.lua", []byte(formatted), 0644)
		if err != nil {
			return err
		}

		gitIgnore := ".ozon/\nbuild\n.cache/\n"
		err = os.WriteFile(".gitignore", []byte(gitIgnore), 0644)
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
