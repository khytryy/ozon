package ozon

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Shopify/go-lua"
	"github.com/khytryy/ozon/internal/build"
)

func TestParseExtraArgs(t *testing.T) {
	parsed := ParseExtraArgs([]string{"build", "--release", "--target=arm", "--", "file.c"})

	if len(parsed.positional) != 3 || parsed.positional[0] != "build" ||
		parsed.positional[1] != "--" || parsed.positional[2] != "file.c" {
		t.Fatalf("positional = %#v", parsed.positional)
	}
	if _, ok := parsed.opts["release"]; !ok {
		t.Fatal("release flag missing")
	}
	if parsed.opts["target"] != "arm" {
		t.Fatalf("target = %q, want arm", parsed.opts["target"])
	}

	state := lua.NewState()
	lua.OpenLibraries(state)
	state.PushString("release")
	if got := Flag(state, parsed); got != 1 {
		t.Fatalf("Flag returned %d values", got)
	}
	if !state.ToBoolean(-1) {
		t.Fatal("Flag returned false for --release")
	}

	state.SetTop(0)
	state.PushString("target")
	if got := Option(state, parsed); got != 1 {
		t.Fatalf("Option returned %d values", got)
	}
	val, _ := state.ToString(-1)
	if val != "arm" {
		t.Fatalf("Option = %q, want arm", val)
	}
}

func TestRepoName(t *testing.T) {
	tests := map[string]string{
		"https://github.com/acme/widget.git": "widget",
		"git@github.com:acme/widget.git":     "widget",
		"/tmp/acme/widget":                   "widget",
	}
	for input, want := range tests {
		got, err := repoName(input)
		if err != nil {
			t.Fatalf("repoName(%q): %v", input, err)
		}
		if got != want {
			t.Fatalf("repoName(%q) = %q, want %q", input, got, want)
		}
	}
	if _, err := repoName("https://example.com/"); err == nil {
		t.Fatal("repoName accepted a repository with no name")
	}
}

func TestOptimizationToCMakeArg(t *testing.T) {
	tests := []struct {
		opt  *build.Optimize
		want string
	}{
		{nil, "-DCMAKE_BUILD_TYPE=Debug"},
		{optimize(build.OptimizeDebug), "-DCMAKE_BUILD_TYPE=Debug"},
		{optimize(build.OptimizeReleaseFast), "-DCMAKE_BUILD_TYPE=Release"},
		{optimize(build.OptimizeReleaseSmall), "-DCMAKE_BUILD_TYPE=MinSizeRel"},
	}
	for _, tt := range tests {
		if got := optimizationToCMakeArg(tt.opt); got != tt.want {
			t.Fatalf("optimizationToCMakeArg(%v) = %q, want %q", tt.opt, got, tt.want)
		}
	}
}

func optimize(opt build.Optimize) *build.Optimize {
	return &opt
}

func TestAddSourceDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "nested"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.c"), []byte(""), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "nested", "other.c"), []byte(""), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ignored.h"), []byte(""), 0644); err != nil {
		t.Fatal(err)
	}

	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })

	state := lua.NewState()
	state.PushString(".")
	if got := AddSourceDir(state); got != 1 {
		t.Fatalf("AddSourceDir returned %d values", got)
	}
	if state.RawLength(-1) != 2 {
		t.Fatalf("source table length = %d, want 2", state.RawLength(-1))
	}

	found := map[string]bool{}
	for i := 1; i <= 2; i++ {
		state.RawGetInt(-1, i)
		src, _ := state.ToString(-1)
		found[src] = true
		state.Pop(1)
	}
	if !found["main.c"] || !found["nested"+string(filepath.Separator)+"other.c"] {
		t.Fatalf("sources = %#v", found)
	}
}

func TestIsUnixMatchesRuntime(t *testing.T) {
	state := lua.NewState()
	if got := IsUnix(state); got != 1 {
		t.Fatalf("IsUnix returned %d values", got)
	}
	want := runtime.GOOS == "linux" || runtime.GOOS == "darwin" ||
		runtime.GOOS == "freebsd" || runtime.GOOS == "openbsd" ||
		runtime.GOOS == "netbsd" || runtime.GOOS == "solaris" ||
		runtime.GOOS == "aix" || runtime.GOOS == "android" ||
		runtime.GOOS == "dragonfly" || runtime.GOOS == "hurd" ||
		runtime.GOOS == "illumos" || runtime.GOOS == "ios"
	if state.ToBoolean(-1) != want {
		t.Fatalf("IsUnix = %v, want %v", state.ToBoolean(-1), want)
	}
}
