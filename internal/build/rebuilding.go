package build

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func CleanRel(path, root string) string {
	cleanRoot := filepath.Clean(root)
	cleanPath := filepath.Clean(path)
	rel, err := filepath.Rel(cleanRoot, cleanPath)
	if err != nil {
		return cleanPath
	}
	return rel
}

func NeedsRebuilding(dir string, fpath string) (bool, error) {
	// All timestamps get stored like:
	// 	src/main.c -> .ozon/src/main.c.tmp
	// And they contain the 64-bit unix timestamp in nanoseconds

	// Read the timestamp
	rel, err := filepath.Rel(dir, fpath)
	if err != nil {
		return false, err
	}

	b, err := os.ReadFile(filepath.Join(".ozon", rel+".tmp"))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return true, nil
		}

		return false, err
	}

	str := strings.TrimSpace(string(b)) // Just in case...
	i, err := strconv.ParseInt(str, 10, 64)

	if err != nil {
		return true, nil
	}

	// Read the file's timestamp
	info, err := os.Stat(fpath)
	if err != nil {
		return false, err
	}

	if info.ModTime().UnixNano() != i {
		return true, nil
	}

	return false, nil
}

func SaveTimestamp(dir string, fpath string) error {
	srcPath := filepath.Join(dir, fpath)
	info, err := os.Stat(srcPath)
	if err != nil {
		return err
	}

	rel := filepath.Clean(fpath)
	if strings.HasPrefix(rel, filepath.Clean(dir)+string(filepath.Separator)) {
		rel = CleanRel(rel, dir)
	}

	str := strconv.FormatInt(info.ModTime().UnixNano(), 10)
	tmpPath := filepath.Join(dir, ".ozon", rel+".tmp")

	if err := os.MkdirAll(filepath.Dir(tmpPath), 0755); err != nil {
		return err
	}

	return os.WriteFile(tmpPath, []byte(str), 0644)
}
