package cmd

import (
	"runtime"
	"sync"

	"github.com/Shopify/go-lua"
	"github.com/khytryy/ozon/internal/build"
	"github.com/khytryy/ozon/internal/ozon"
)

func createOzonLib(state *lua.State, luaLock *sync.Mutex, extraArgs []string, exportCompileCommands *bool, compileCommands *build.CompileCommands, ccLock *sync.Mutex) {
	parsed := ozon.ParseExtraArgs(extraArgs)

	// A counter that gets incremented every time a Lua step is created and
	// used as a key to store the function in Lua's registry
	luaStepCounter := 3

	lua.NewLibrary(state, []lua.RegistryFunction{
		{
			Name:     "add_source_dir",
			Function: ozon.AddSourceDir,
		},
		{
			Name: "compile",
			Function: func(state *lua.State) int {
				return ozon.Compile(state, exportCompileCommands, compileCommands, ccLock)
			},
		},
		{
			Name: "executable",
			Function: func(state *lua.State) int {
				return ozon.Executable(state, exportCompileCommands, compileCommands, ccLock)
			},
		},
		{
			Name: "library",
			Function: func(state *lua.State) int {
				return ozon.Library(state, exportCompileCommands, compileCommands, ccLock)
			},
		},
		{
			Name:     "fetch_git",
			Function: ozon.FetchGit,
		},
		{
			Name:     "cmake",
			Function: ozon.CMake,
		},
		{
			Name: "add_step",
			Function: func(state *lua.State) int {
				return ozon.AddStep(state, &graph)
			},
		},
		{
			Name:     "add_step_dependency",
			Function: ozon.AddStepDependency,
		},
		{
			// Takes in a name and a default value, returns default if the flag wasn't found
			Name: "flag",
			Function: func(state *lua.State) int {
				return ozon.Flag(state, parsed)
			},
		},
		{
			// Returns the value of the option or a second arg as a default. Returns nil if not found
			Name: "option",
			Function: func(state *lua.State) int {
				return ozon.Option(state, parsed)
			},
		},
		{
			Name:     "is_unix",
			Function: ozon.IsUnix,
		},
		{
			Name: "export_compile_commands",
			Function: func(state *lua.State) int {
				return ozon.ExportCompileCommands(state, exportCompileCommands)
			},
		},
		{
			Name: "lua",
			Function: func(state *lua.State) int {
				return ozon.Lua(state, luaStepCounter, luaLock)
			},
		},
	})

	// Push the enums
	state.PushInteger(int(build.OptimizeDebug))
	state.SetField(-2, "Debug")

	state.PushInteger(int(build.OptimizeReleaseFast))
	state.SetField(-2, "ReleaseFast")

	state.PushInteger(int(build.OptimizeReleaseSmall))
	state.SetField(-2, "ReleaseSmall")

	state.PushInteger(int(build.LinkageDynamic))
	state.SetField(-2, "Dynamic")

	state.PushInteger(int(build.LinkageStatic))
	state.SetField(-2, "Static")

	// Push the GOOS var
	state.PushString(runtime.GOOS)
	state.SetField(-2, "os")

	// Make ozon global
	state.SetGlobal("ozon")
}
