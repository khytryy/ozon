package build

import (
	"testing"

	"github.com/Shopify/go-lua"
)

func luaStateWithGlobal(t *testing.T, source, name string) (*lua.State, func()) {
	t.Helper()
	state := lua.NewState()
	lua.OpenLibraries(state)
	if err := lua.LoadString(state, source); err != nil {
		t.Fatal(err)
	}
	if err := state.ProtectedCall(0, 0, 0); err != nil {
		t.Fatal(err)
	}
	state.Global(name)
	return state, func() {}
}

func TestLuaToExecInfo(t *testing.T) {
	state, cleanup := luaStateWithGlobal(t, `
cfg = {
  name = "app",
  serialize = true,
  sources = {"main.c", "util.c"},
  includes = {"include"},
  optimize = 2,
  toolchain = "clang",
  libs = {"m"},
  lib_includes = {"/usr/local/lib"},
  raw_flags = {"-Werror"}
}
`, "cfg")
	defer cleanup()

	got := LuaToExecInfo(state)
	if got.Name != "app" || !got.Serialize {
		t.Fatalf("unexpected step base: %+v", got.stepBase)
	}
	if got.Toolchain != "clang" {
		t.Fatalf("Toolchain = %q, want clang", got.Toolchain)
	}
	if got.Opt == nil || *got.Opt != OptimizeReleaseFast {
		t.Fatalf("Optimize = %v, want ReleaseFast", got.Opt)
	}
	if len(got.Sources) != 2 || got.Sources[1] != "util.c" {
		t.Fatalf("Sources = %#v", got.Sources)
	}
	if len(got.Includes) != 1 || got.Includes[0] != "include" {
		t.Fatalf("Includes = %#v", got.Includes)
	}
	if len(got.Libs) != 1 || got.Libs[0] != "m" {
		t.Fatalf("Libs = %#v", got.Libs)
	}
}

func TestLuaToFetchAndCMakeInfo(t *testing.T) {
	state, cleanup := luaStateWithGlobal(t, `
fetch = {name="deps", serialize=false, repo="https://example.com/acme/widget.git", commit="a1b2c3d4", shallow=true}
`, "fetch")
	fetch := LuaToFetchGitInfo(state)
	cleanup()

	if fetch.Name != "deps" || fetch.Repo != "https://example.com/acme/widget.git" {
		t.Fatalf("unexpected fetch info: %+v", fetch)
	}
	if fetch.Commit != "a1b2c3d4" || !fetch.Shallow {
		t.Fatalf("unexpected commit/shallow: %+v", fetch)
	}

	state, cleanup = luaStateWithGlobal(t, `
cmake = {name="project", serialize=true, project="vendor/lib", args={"-DFOO=1"}, install=true, optimize=1}
`, "cmake")
	defer cleanup()
	cmake := LuaToCMakeInfo(state)
	if cmake.Project != "vendor/lib" || !cmake.Install {
		t.Fatalf("unexpected CMake info: %+v", cmake)
	}
	if len(cmake.Args) != 1 || cmake.Args[0] != "-DFOO=1" {
		t.Fatalf("Args = %#v", cmake.Args)
	}
	if cmake.Opt == nil || *cmake.Opt != OptimizeReleaseSmall {
		t.Fatalf("Optimize = %v, want ReleaseSmall", cmake.Opt)
	}
}
