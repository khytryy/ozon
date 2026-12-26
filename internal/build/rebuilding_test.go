package build

import (
	"os"
	"path/filepath"
	"testing"
)

func withTempWorkingDir(t *testing.T) string {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(old); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})
	return dir
}

func TestCleanRel(t *testing.T) {
	dir := t.TempDir()

	got, err := CleanRel(filepath.Join("src", "main.c"), dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join("src", "main.c") {
		t.Fatalf("CleanRel() = %q, want %q", got, filepath.Join("src", "main.c"))
	}

	got, err = CleanRel(filepath.Join(dir, "src", "main.c"), dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join("src", "main.c") {
		t.Fatalf("CleanRel() = %q, want %q", got, filepath.Join("src", "main.c"))
	}

	_, err = CleanRel(filepath.Join(dir, "..", "outside.c"), dir)
	if err == nil {
		t.Fatal("CleanRel accepted a path outside the root")
	}
}

func TestTimestampAndArgsCache(t *testing.T) {
	withTempWorkingDir(t)

	if err := os.MkdirAll("src", 0755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join("src", "main.c")
	if err := os.WriteFile(src, []byte("int main(void) {}"), 0644); err != nil {
		t.Fatal(err)
	}

	needs, err := NeedsRebuilding(src)
	if err != nil {
		t.Fatal(err)
	}
	if !needs {
		t.Fatal("new source should need rebuilding")
	}

	if err := SaveTimestamp(src); err != nil {
		t.Fatal(err)
	}
	needs, err = NeedsRebuilding(src)
	if err != nil {
		t.Fatal(err)
	}
	if needs {
		t.Fatal("unchanged source should not need rebuilding")
	}

	if err := HashArgsFor("app", "-Wall\x00-DTEST"); err != nil {
		t.Fatal(err)
	}
	changed, err := ArgsNeedsRecompilingFor("app", "-Wall\x00-DTEST")
	if err != nil {
		t.Fatal(err)
	}
	if changed {
		t.Fatal("matching arguments should not require recompilation")
	}
	changed, err = ArgsNeedsRecompilingFor("app", "-O2")
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("changed arguments should require recompilation")
	}
}
