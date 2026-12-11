package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init <folder> [name]",
	Short: "Create an empty ozon project",
	Args:  cobra.RangeArgs(1, 2),

	RunE: func(cmd *cobra.Command, args []string) error {
		var name string
		if len(args) != 2 {
			name = "foo"
		} else {
			name = args[1]
		}

		err := os.MkdirAll(filepath.Join(args[0], "src"), 0777)
		if err != nil {
			return err
		}

		main := `#include <stdio.h>

int main() {
	printf("Hello, world!");
	return 0;
}

`
		err = os.WriteFile(filepath.Join(args[0], "src", "main.c"), []byte(main), 0644)
		if err != nil {
			return err
		}

		err = os.MkdirAll(filepath.Join(args[0], "include"), 0777)
		if err != nil {
			return err
		}

		ozonBuild := `local executable = ozon.executable(
    {
        name      = "%s",
        sources   = ozon.add_source_dir("src"),
        includes  = { "include" }
    }
)

ozon.add_step(executable)
`
		formatted := fmt.Sprintf(ozonBuild, name)
		err = os.WriteFile(filepath.Join(args[0], "ozon_build.lua"), []byte(formatted), 0644)
		if err != nil {
			return err
		}

		gitIgnore := ".ozon/\nbuild\n"
		err = os.WriteFile(filepath.Join(args[0], ".gitignore"), []byte(gitIgnore), 0644)
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
