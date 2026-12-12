package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Shopify/go-lua"
	"github.com/fatih/color"
	"github.com/khytryy/ozon/internal/build"
	"github.com/spf13/cobra"
	"github.com/theckman/yacspin"
)

var dir string
var graph build.Graph
var spinner *yacspin.Spinner

var buildCmd = &cobra.Command{
	Use:   "build <folder>",
	Short: "Build the project",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg := yacspin.Config{
			Frequency:         100 * time.Millisecond,
			CharSet:           yacspin.CharSets[11],
			Suffix:            " ",
			SuffixAutoColon:   true,
			StopCharacter:     "✓",
			StopColors:        []string{"fgGreen"},
			StopMessage:       "done",
			StopFailCharacter: "✗",
			StopFailColors:    []string{"fgRed"},
			StopFailMessage:   "failed",
		}

		s, err := yacspin.New(cfg)
		if err != nil {
			fmt.Printf("ozon: error: spinner: %v\n", err)
		}

		spinner = s

		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

		defer signal.Stop(sigCh)

		go func() {
			<-sigCh

			_ = spinner.StopFail()
			os.Exit(0)
		}()

		dir = filepath.Clean(args[0])

		state := lua.NewState()
		lua.OpenLibraries(state)

		os.MkdirAll(filepath.Join(dir, ".ozon"), 0777)

		createOzonLib(state)

		err = lua.DoFile(state, filepath.Join(dir, "ozon_build.lua"))
		if err != nil {
			fmt.Printf("ozon: error: lua: %v\n", err)
			os.Exit(1)
		}

		for _, step := range graph.Steps {
			err := step.Runner()
			if err != nil {
				fmt.Printf("ozon: error executing step %s: %v\n", step.Name, err)
				os.Exit(1)
			}
		}

		fmt.Printf("ozon: %s\n", color.HiGreenString("build finished"))
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
}
