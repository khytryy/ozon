package build

import "github.com/Shopify/go-lua"

func LuaToOptimize(state *lua.State) Optimize {
	optimize := lua.CheckInteger(state, -1)

	return Optimize(optimize)
}

func LuaToExecInfo(state *lua.State) ExecInfo {
	// Check if it's a table
	lua.CheckType(state, 1, lua.TypeTable)

	// Executable name
	state.Field(1, "name")
	name := lua.CheckString(state, -1)
	state.Pop(1)

	// Source files ("src/main.c", ...)
	state.Field(1, "sources")
	lua.CheckType(state, -1, lua.TypeTable)

	sourcesIdx := state.Top()
	srcLen := state.RawLength(sourcesIdx)

	sources := make([]string, 0, srcLen)

	for i := 1; i <= srcLen; i++ {
		state.RawGetInt(sourcesIdx, i)
		sources = append(sources, lua.CheckString(state, -1))
		state.Pop(1)
	}
	state.Pop(1) // Pop it!

	// Includes as folders
	var includes []string
	state.Field(1, "includes")

	if !state.IsNil(-1) {
		lua.CheckType(state, -1, lua.TypeTable)

		incIdx := state.Top()
		incLen := state.RawLength(incIdx)

		includes = make([]string, 0, incLen)

		for i := 1; i <= incLen; i++ {
			state.RawGetInt(incIdx, i)
			includes = append(includes, lua.CheckString(state, -1))

			state.Pop(1)
		}
	}
	state.Pop(1)

	// Optional optimize field
	var opt *Optimize
	state.Field(1, "optimize")

	if !state.IsNil(-1) {
		luaOpt := LuaToOptimize(state)
		opt = &luaOpt
	}
	state.Pop(1)

	return ExecInfo{
		Name:     name,
		Sources:  sources,
		Includes: includes,
		Opt:      opt,
	}
}
