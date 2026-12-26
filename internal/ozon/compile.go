package ozon

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/Shopify/go-lua"
	"github.com/khytryy/ozon/internal/build"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

func compileStep(progress *mpb.Progress,
	execInfo build.ExecInfo,
	exportCompileCommands bool,
	compileCommands *build.CompileCommands,
	ccLock *sync.Mutex,
) (*atomic.Value, error) {

	// Add the include flags with -I
	var includeFlags []string
	for _, inc := range execInfo.Includes {
		includeFlags = append(includeFlags, "-I"+inc)
	}

	// Add the library search path flags with -L
	var libIncludesFlags []string
	for _, libInc := range execInfo.LibIncludes {
		libIncludesFlags = append(libIncludesFlags, "-L"+libInc)
	}

	// Add the library flags with -l
	var libFlags []string
	for _, lib := range execInfo.Libs {
		libFlags = append(libFlags, "-l"+lib)
	}

	// Add the raw flags
	var rawFlags []string
	for _, flag := range execInfo.RawFlags {
		rawFlags = append(rawFlags, flag)
	}

	optimize := build.OptimizeDebug
	if execInfo.Opt != nil {
		optimize = *execInfo.Opt
	}

	var optimizeFlags []string
	switch optimize {
	case build.OptimizeDebug:
		optimizeFlags = []string{"-O0", "-g"}
	case build.OptimizeReleaseFast:
		optimizeFlags = []string{"-O2", "-DNDEBUG"}
	case build.OptimizeReleaseSmall:
		optimizeFlags = []string{"-Os", "-DNDEBUG"}
	default:
		return nil, fmt.Errorf("unknown optimization flag")
	}

	// Since we already know the size of every flag, allocate compileOptions with the sum as the
	// capacity
	compileOptions := make([]string, 0, len(rawFlags)+len(includeFlags)+len(libIncludesFlags)+len(libFlags)+2)

	// Add all of that to compileOptions
	compileOptions = append(compileOptions, rawFlags...)
	compileOptions = append(compileOptions, includeFlags...)
	compileOptions = append(compileOptions, libIncludesFlags...)
	compileOptions = append(compileOptions, libFlags...)
	compileOptions = append(compileOptions, "-Wall", "-Wextra")

	// Check if everything needs recompiling by hashing compileOptions
	argsChanged, err := build.ArgsNeedsRecompilingFor(execInfo.Name, strings.Join(compileOptions, "\x00"))
	if err != nil {
		return nil, err
	}

	// Filter out everything that actually needs rebuilding
	var rebuildSources []string
	for _, src := range execInfo.Sources {
		ok, err := build.NeedsRebuilding(src)
		if err != nil {
			return nil, err
		}

		// If args changed then it's always true
		if argsChanged || ok {
			rebuildSources = append(rebuildSources, src)
		}
	}

	barName := new(atomic.Value)
	barName.Store(fmt.Sprintf("step %s ", execInfo.Name))

	// Create a fancy progress bar
	bar := progress.AddBar(int64(len(rebuildSources)),
		mpb.PrependDecorators(
			decor.Any(func(decor.Statistics) string {
				return barName.Load().(string)
			}, decor.WC{W: 20, C: decor.DindentRight}),

			decor.CountersNoUnit("%d/%d files"),
		),
		mpb.AppendDecorators(decor.Percentage()),
	)

	// Derefence compileCommands so we can actually use it
	cc := *compileCommands

	if exportCompileCommands {
		// Get the CWD
		cwd, err := os.Getwd()
		if err != nil {
			return nil, err
		}

		// Look up the absolute path to the toolchain
		compilerAbsolute, err := exec.LookPath(execInfo.Toolchain)
		if err != nil {
			return nil, err
		}

		for _, src := range execInfo.Sources {
			ext := filepath.Ext(src)
			objPath := filepath.Join("build", strings.TrimSuffix(src, ext)+".o")

			absoluteCmd := []string{compilerAbsolute, "-c", src, "-o", objPath}
			absoluteCmd = append(absoluteCmd, rawFlags...)
			absoluteCmd = append(absoluteCmd, libIncludesFlags...)
			absoluteCmd = append(absoluteCmd, libFlags...)
			absoluteCmd = append(absoluteCmd, includeFlags...)
			absoluteCmd = append(absoluteCmd, optimizeFlags...)
			absoluteCmd = append(absoluteCmd, "-Wall", "-Wextra")

			// Append the compile command to the list
			ccLock.Lock()
			cc = append(cc, build.CompileCommand{
				Directory: cwd,
				Arguments: absoluteCmd,
				File:      src,
			})

			*compileCommands = cc
			ccLock.Unlock()
		}
	}

	for _, src := range rebuildSources {
		ext := filepath.Ext(src)

		srcPath := src
		objPath := filepath.Join("build", strings.TrimSuffix(src, ext)+".o")

		err := os.MkdirAll(filepath.Dir(objPath), 0755)
		if err != nil {
			return nil, err
		}

		barName.Store(fmt.Sprintf("step %s: %s ", execInfo.Name, src))

		// Build the command
		var cmd []string
		cmd = append(cmd, rawFlags...)
		cmd = append(cmd, "-c", srcPath, "-o", objPath)
		cmd = append(cmd, includeFlags...)
		cmd = append(cmd, optimizeFlags...)
		cmd = append(cmd, "-Wall", "-Wextra")

		ccCmd := exec.Command(execInfo.Toolchain, cmd...)
		out, err := ccCmd.CombinedOutput()

		if len(out) != 0 {
			fmt.Println()
			fmt.Println(string(out))
		}

		if err != nil {
			return nil, err
		}

		// Update the timestamp for the source
		err = build.SaveTimestamp(src)
		if err != nil {
			return nil, err
		}
		bar.Increment()
	}

	err = build.HashArgsFor(execInfo.Name, strings.Join(compileOptions, "\x00"))
	if err != nil {
		return nil, err
	}

	return barName, nil
}

func Compile(state *lua.State,
	exportCompileCommands *bool,
	compileCommands *build.CompileCommands,
	ccLock *sync.Mutex,
) int {
	execInfo := build.LuaToExecInfo(state)

	step := build.Step{
		Name: execInfo.Name,
		Runner: func(progress *mpb.Progress) error {
			_, err := compileStep(progress, execInfo, *exportCompileCommands, compileCommands, ccLock)
			return err
		},
	}
	state.PushUserData(&step)
	return 1
}
