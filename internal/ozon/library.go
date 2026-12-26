package ozon

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/Shopify/go-lua"
	"github.com/khytryy/ozon/internal/build"
	"github.com/vbauerster/mpb/v8"
)

func Library(state *lua.State,
	exportCompileCommands *bool,
	compileCommands *build.CompileCommands,
	ccLock *sync.Mutex,
) int {
	libInfo := build.LuaToLibInfo(state)
	rawFlags := append([]string(nil), libInfo.RawFlags...)
	if libInfo.Link == build.LinkageDynamic {
		rawFlags = append(rawFlags, "-fPIC")
	}

	execInfo := build.ExecInfo{
		Name:        libInfo.Name,
		Sources:     libInfo.Sources,
		Includes:    libInfo.Includes,
		Opt:         libInfo.Opt,
		Toolchain:   libInfo.Toolchain,
		Libs:        libInfo.Libs,
		LibIncludes: libInfo.LibIncludes,
		RawFlags:    rawFlags,
	}

	step := build.Step{
		Name: libInfo.Name,
		Runner: func(progress *mpb.Progress) error {
			barName, err := compileStep(progress, execInfo, *exportCompileCommands, compileCommands, ccLock)
			if err != nil {
				return err
			}

			err = os.MkdirAll("build", 0777)
			if err != nil {
				return err
			}

			cmd := []string{}

			if libInfo.Link == build.LinkageStatic {
				cmd = append(cmd, "rcs")
				cmd = append(cmd, filepath.Join("build", "lib"+libInfo.Name+".a"))

				for _, src := range libInfo.Sources {
					ext := filepath.Ext(src)
					objPath := filepath.Join("build", strings.TrimSuffix(src, ext)+".o")

					cmd = append(cmd, objPath)
				}

				barName.Store(fmt.Sprintf("step %s: linking", libInfo.Name))

				linkCmd := exec.Command("ar", cmd...)
				out, err := linkCmd.CombinedOutput()

				if len(out) != 0 {
					fmt.Println()
					fmt.Println(string(out))
				}

				if err != nil {
					return err
				}
			} else {
				cmd = append(cmd, "-shared")

				for _, src := range libInfo.Sources {
					ext := filepath.Ext(src)
					objPath := filepath.Join("build", strings.TrimSuffix(src, ext)+".o")

					cmd = append(cmd, objPath)
				}

				for _, libInc := range libInfo.LibIncludes {
					cmd = append(cmd, "-L"+libInc)
				}
				for _, lib := range libInfo.Libs {
					cmd = append(cmd, "-l"+lib)
				}
				cmd = append(cmd, "-o", filepath.Join("build", "lib"+libInfo.Name+".so"))

				barName.Store(fmt.Sprintf("step %s: linking", libInfo.Name))

				linkCmd := exec.Command("cc", cmd...)
				out, err := linkCmd.CombinedOutput()

				if len(out) != 0 {
					fmt.Println()
					fmt.Println(string(out))
				}

				if err != nil {
					return err
				}
			}

			return nil
		},
	}

	state.PushUserData(&step)

	return 1
}
