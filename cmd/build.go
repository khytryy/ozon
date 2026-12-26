package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/Shopify/go-lua"
	"github.com/fatih/color"
	"github.com/khytryy/ozon/internal/build"
	"github.com/spf13/cobra"
	"github.com/vbauerster/mpb/v8"
)

var graph build.Graph
var exportCompileCommands bool

var buildCmd = &cobra.Command{
	Use:   "build [-- args]",
	Short: "Build the project",
	Args: func(cmd *cobra.Command, args []string) error {
		beforeDLine := args
		n := cmd.ArgsLenAtDash()
		if n >= 0 {
			beforeDLine = args[:n]
		}
		if len(beforeDLine) != 0 {
			return fmt.Errorf("expected no arguments, got %d", len(beforeDLine))
		}
		return nil
	},

	Run: func(cmd *cobra.Command, args []string) {
		exportCompileCommands = false
		compileCommands := build.CompileCommands{}

		// Split the args into extra
		var extra []string

		n := cmd.ArgsLenAtDash()
		if n >= 0 {
			extra = args[n:]
			args = args[:n]
		}

		// Create a WaitGroup and a Progress instance with it.
		// A WaitGroup is needed since mpb creates a Goroutine (and we too),
		// so we have to wait for them to be done before exiting.
		waitGroup := new(sync.WaitGroup)
		prog := mpb.New(mpb.WithWaitGroup(waitGroup))

		// Load all Lua libraries
		state := lua.NewState()
		lua.OpenLibraries(state)

		// Create the .ozon dir and create the main ozon library
		os.MkdirAll(".ozon", 0777)

		// Create a lock for Lua state when running a Lua step
		// Also create a lock for compileCommands
		luaLock, ccLock := sync.Mutex{}, sync.Mutex{}

		createOzonLib(state, &luaLock, extra, &exportCompileCommands, &compileCommands, &ccLock)

		// Run the script
		err := lua.DoFile(state, "ozon_build.lua")
		if err != nil {
			fmt.Printf("ozon: error: lua: %v\n", err)
			os.Exit(1)
		}

		statuses := build.StepStatuses{
			Statuses: make(map[string]*build.StepStatus),
			Mu:       sync.Mutex{},
		}

		// For each step, register it in the step statuses and it's dependencies
		for _, step := range graph.Steps {
			// Check if the name already exists
			_, ok := statuses.Statuses[step.Name]
			if ok {
				fmt.Printf("ozon: error: step name %s redefined\n", step.Name)
				os.Exit(1)
			}

			// Store the step
			statuses.Statuses[step.Name] = &build.StepStatus{
				Done: make(chan bool),
			}

			// Store the step's dependencies too
			for _, dep := range step.Dependencies {
				// Same thing here...
				_, ok := statuses.Statuses[dep.Name]
				if ok {
					fmt.Printf("ozon: error: step name %s redefined\n", dep.Name)
					os.Exit(1)
				}

				statuses.Statuses[dep.Name] = &build.StepStatus{
					Done: make(chan bool),
				}
			}
		}

		// Make an error channel for the goroutines
		errorCh := make(chan build.StepRunnerError, len(graph.Steps))

		// Make a new array for serial steps
		serializedSteps := make([]*build.Step, 0)

		// Run every step in a goroutine
		for _, step := range graph.Steps {
			if step.Serialize {
				// Add it to the array
				serializedSteps = append(serializedSteps, step)
			} else {
				// Spawn a goroutine for it
				waitGroup.Go(func() {
					// Create a stack for each goroutine
					stack := make([]string, 0)

					// Write the error to the error channel
					err := runStep(prog, &statuses, *step, stack)
					errorCh <- build.StepRunnerError{
						Name:  step.Name,
						Error: err,
					}
				})
			}
		}

		// Run the serialized steps
		for _, step := range serializedSteps {
			// Create a stack for runStep and run it
			stack := []string{}
			err := runStep(prog, &statuses, *step, stack)

			// Push the error to the channel
			errorCh <- build.StepRunnerError{
				Name:  step.Name,
				Error: err,
			}
		}

		// Wait for the steps to finish and then close the channel
		waitGroup.Wait()
		close(errorCh)

		if exportCompileCommands {
			// Convert the struct into a JSON
			b, err := json.Marshal(compileCommands)
			if err != nil {
				fmt.Printf("ozon: error exporting compile_commands.json: %v\n", err)
				os.Exit(1)
			}

			// Write the file
			err = os.WriteFile("compile_commands.json", b, os.ModePerm)
			if err != nil {
				fmt.Printf("ozon: error exporting compile_commands.json: %v\n", err)
				os.Exit(1)
			}
		}

		errors := 0

		// Print every error
		for err := range errorCh {
			if err.Error != nil {
				fmt.Printf("ozon: error running step %s: %v\n", err.Name, err.Error)
				errors++
			}
		}

		if errors != 0 {
			os.Exit(1)
		}

		fmt.Printf("ozon: %s\n", color.HiGreenString("build finished"))
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
}
