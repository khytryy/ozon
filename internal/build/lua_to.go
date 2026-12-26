package build

import (
	"strconv"

	"github.com/Shopify/go-lua"
)

func LuaToOptimize(state *lua.State) Optimize {
	optimize := lua.CheckInteger(state, -1)

	return Optimize(optimize)
}

func LuaToLinkage(state *lua.State) Linkage {
	linkage := lua.CheckInteger(state, -1)

	return Linkage(linkage)
}

func luaToStepBase(state *lua.State) stepBase {
	state.Field(1, "name")
	name := lua.CheckString(state, -1)
	state.Pop(1)

	state.Field(1, "serialize")
	serialize := false

	if !state.IsNoneOrNil(-1) {
		serialize = state.ToBoolean(-1)
	}
	state.Pop(1)

	return stepBase{
		Name:      name,
		Serialize: serialize,
	}
}

func luaToCompileBase(state *lua.State) compileBase {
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
	state.Pop(1)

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

	var opt *Optimize
	state.Field(1, "optimize")
	if !state.IsNil(-1) {
		luaOpt := LuaToOptimize(state)
		opt = &luaOpt
	}
	state.Pop(1)

	toolchain := "cc"
	state.Field(1, "toolchain")
	if !state.IsNil(-1) {
		toolchain = lua.CheckString(state, -1)
	}
	state.Pop(1)

	var libIncludes []string
	state.Field(1, "lib_includes")
	if !state.IsNil(-1) {
		lua.CheckType(state, -1, lua.TypeTable)

		libIncIdx := state.Top()
		libIncLen := state.RawLength(libIncIdx)
		libIncludes = make([]string, 0, libIncLen)
		for i := 1; i <= libIncLen; i++ {
			state.RawGetInt(libIncIdx, i)
			libIncludes = append(libIncludes, lua.CheckString(state, -1))
			state.Pop(1)
		}
	}
	state.Pop(1)

	var rawFlags []string
	state.Field(1, "raw_flags")
	if !state.IsNil(-1) {
		lua.CheckType(state, -1, lua.TypeTable)

		rflagsIdx := state.Top()
		rflagsLen := state.RawLength(rflagsIdx)
		rawFlags = make([]string, 0, rflagsLen)
		for i := 1; i <= rflagsLen; i++ {
			state.RawGetInt(rflagsIdx, i)
			rawFlags = append(rawFlags, lua.CheckString(state, -1))
			state.Pop(1)
		}
	}
	state.Pop(1)

	var libs []string
	state.Field(1, "libs")
	if !state.IsNil(-1) {
		lua.CheckType(state, -1, lua.TypeTable)

		libsIdx := state.Top()
		libsLen := state.RawLength(libsIdx)
		libs = make([]string, 0, libsLen)
		for i := 1; i <= libsLen; i++ {
			state.RawGetInt(libsIdx, i)
			libs = append(libs, lua.CheckString(state, -1))
			state.Pop(1)
		}
	}
	state.Pop(1)

	return compileBase{
		Sources:   sources,
		Includes:  includes,
		Opt:       opt,
		Toolchain: toolchain,

		RawFlags:    rawFlags,
		LibIncludes: libIncludes,
		Libs:        libs,
	}
}

func LuaToExecInfo(state *lua.State) ExecInfo {
	// Check if it's a table
	lua.CheckType(state, 1, lua.TypeTable)

	return ExecInfo{
		stepBase:    luaToStepBase(state),
		compileBase: luaToCompileBase(state),
	}
}

func LuaToLibInfo(state *lua.State) LibInfo {
	// Check if it's a table
	lua.CheckType(state, 1, lua.TypeTable)

	compileInfo := luaToCompileBase(state)

	// Linkage field
	state.Field(1, "linkage")
	linkage := LuaToLinkage(state)
	state.Pop(1)

	return LibInfo{
		stepBase:    luaToStepBase(state),
		compileBase: compileInfo,
		Link:        linkage,
	}
}

func LuaToFetchGitInfo(state *lua.State) FetchGitInfo {
	// Check if it's a table
	lua.CheckType(state, 1, lua.TypeTable)

	step := luaToStepBase(state)

	// Repo "path"
	state.Field(1, "repo")
	repo := lua.CheckString(state, -1)
	state.Pop(1)

	// Optional Git tag
	state.Field(1, "tag")
	typ := state.TypeOf(-1)

	var tag string
	var commit string
	switch typ {
	case lua.TypeString:
		tag, _ = state.ToString(-1)
	case lua.TypeNumber:
		i, _ := state.ToInteger(-1)
		commit = strconv.Itoa(i)
	}
	state.Pop(1)

	// Optional commit hash. Numeric values remain accepted for Lua compatibility.
	state.Field(1, "commit")
	typ = state.TypeOf(-1)

	switch typ {
	case lua.TypeNumber:
		i, _ := state.ToInteger(-1)
		commit = strconv.Itoa(i)
	case lua.TypeString:
		commit, _ = state.ToString(-1)
	}
	state.Pop(1)

	// Optional shallow field
	shallow := false
	state.Field(1, "shallow")

	if !state.IsNil(-1) {
		shallow = state.ToBoolean(-1)
	}
	state.Pop(1)

	return FetchGitInfo{
		stepBase: step,
		Repo:     repo,
		Shallow:  shallow,
		Tag: GitTag{
			Tag:    tag,
			Commit: commit,
		},
	}
}

func LuaToCMakeInfo(state *lua.State) CmakeInfo {
	// Check if it's a table
	lua.CheckType(state, 1, lua.TypeTable)

	step := luaToStepBase(state)

	// Project name
	state.Field(1, "project")
	project := lua.CheckString(state, -1)
	state.Pop(1)

	// Args
	state.Field(1, "args")
	lua.CheckType(state, -1, lua.TypeTable)

	argsIdx := state.Top()
	argsLen := state.RawLength(argsIdx)

	args := make([]string, 0, argsLen)

	for i := 1; i <= argsLen; i++ {
		state.RawGetInt(argsIdx, i)
		args = append(args, lua.CheckString(state, -1))
		state.Pop(1)
	}
	state.Pop(1) // Pop it!

	// Optional install field
	install := false
	state.Field(1, "install")
	if !state.IsNil(-1) {
		lua.CheckType(state, -1, lua.TypeBoolean)
		install = state.ToBoolean(-1)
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

	return CmakeInfo{
		stepBase: step,
		Project:  project,
		Install:  install,
		Opt:      opt,
		Args:     args,
	}
}

func LuaToLuaStepInfo(state *lua.State, key int) LuaStepInfo {
	// Check if it's a table
	lua.CheckType(state, 1, lua.TypeTable)

	step := luaToStepBase(state)

	// Get the function
	state.Field(1, "func")
	lua.CheckType(state, -1, lua.TypeFunction)

	// Place the function in the registry
	state.RawSetInt(lua.RegistryIndex, key)

	// Save the function key in the step info
	return LuaStepInfo{
		Name:        step.Name,
		FunctionKey: key,
	}
}
