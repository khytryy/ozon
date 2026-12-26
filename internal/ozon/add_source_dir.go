package ozon

import (
	"io/fs"
	"path/filepath"

	"github.com/Shopify/go-lua"
	"github.com/khytryy/ozon/internal/build"
)

func AddSourceDir(state *lua.State) int {
	folder := lua.CheckString(state, 1)
	var sources []string

	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() && filepath.Ext(path) == ".c" {
			rel, err := build.CleanRel(path, ".")
			if err != nil {
				return err
			}

			sources = append(sources, rel)
		}

		return nil
	})

	if err != nil {
		lua.Errorf(state, "WalkDir: %s", err.Error())
	}

	state.CreateTable(len(sources), 0)
	for i, src := range sources {
		state.PushString(src)
		state.RawSetInt(-2, i+1)
	}
	return 1
}
