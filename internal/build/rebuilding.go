package build

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var ErrEscapesRoot = errors.New("path escapes root directory")

func cacheDir() string {
	return ".ozon"
}

func CleanRel(path, root string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}

	var absPath string
	if filepath.IsAbs(path) {
		absPath = filepath.Clean(path)
	} else {
		absPath = filepath.Clean(filepath.Join(absRoot, path))
	}

	rel, err := filepath.Rel(absRoot, absPath)
	if err != nil {
		return "", err
	}

	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: %q outside %q", ErrEscapesRoot, path, root)
	}

	return rel, nil
}

func timestampCachePath(rel string) string {
	return filepath.Join(cacheDir(), rel+".tmp")
}

func argsHashCachePath(key string) string {
	if key == "" {
		return filepath.Join(cacheDir(), "cargs.hash")
	}

	keyHash := sha256.Sum256([]byte(key))
	return filepath.Join(cacheDir(), fmt.Sprintf("cargs.%x.hash", keyHash))
}

func NeedsRebuilding(fpath string) (bool, error) {
	rel, err := CleanRel(fpath, ".")
	if err != nil {
		return false, err
	}

	srcPath := rel
	info, err := os.Stat(srcPath)
	if err != nil {
		return false, err
	}

	b, err := os.ReadFile(timestampCachePath(rel))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return true, nil
		}
		return false, err
	}

	savedNS, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	if err != nil {
		return true, nil
	}

	return info.ModTime().UnixNano() != savedNS, nil
}

func SaveTimestamp(fpath string) error {
	rel, err := CleanRel(fpath, ".")
	if err != nil {
		return err
	}

	srcPath := rel
	info, err := os.Stat(srcPath)
	if err != nil {
		return err
	}

	tmpPath := timestampCachePath(rel)
	if err := os.MkdirAll(filepath.Dir(tmpPath), 0755); err != nil {
		return err
	}

	content := []byte(strconv.FormatInt(info.ModTime().UnixNano(), 10))
	return os.WriteFile(tmpPath, content, 0644)
}

func HashArgs(args string) error {
	return HashArgsFor("", args)
}

func HashArgsFor(key, args string) error {
	err := os.MkdirAll(cacheDir(), 0755)
	if err != nil {
		return err
	}

	sum := sha256.Sum256([]byte(args))
	return os.WriteFile(argsHashCachePath(key), sum[:], 0644)
}

func ArgsNeedsRecompiling(args string) (bool, error) {
	return ArgsNeedsRecompilingFor("", args)
}

func ArgsNeedsRecompilingFor(key, args string) (bool, error) {
	b, err := os.ReadFile(argsHashCachePath(key))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return true, nil
		}
		return false, err
	}

	sum := sha256.Sum256([]byte(args))
	return !bytes.Equal(b, sum[:]), nil
}
