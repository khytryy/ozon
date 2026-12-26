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

func Executable(state *lua.State,
	exportCompileCommands *bool,
	compileCommands *build.CompileCommands,
	ccLock *sync.Mutex,
) int {
	execInfo := build.LuaToExecInfo(state)

	step := build.Step{
		Name: execInfo.Name,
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

			for _, src := range execInfo.Sources {
				ext := filepath.Ext(src)
				objPath := filepath.Join("build", strings.TrimSuffix(src, ext)+".o")

				cmd = append(cmd, objPath)
			}

			cmd = append(cmd, "-o")
			cmd = append(cmd, filepath.Join("build", execInfo.Name))

			for _, libInc := range execInfo.LibIncludes {
				cmd = append(cmd, "-L"+libInc)
			}
			for _, lib := range execInfo.Libs {
				cmd = append(cmd, "-l"+lib)
			}

			barName.Store(fmt.Sprintf("step %s: linking", execInfo.Name))

			linkCmd := exec.Command("cc", cmd...)
			out, err := linkCmd.CombinedOutput()

			if len(out) != 0 {
				fmt.Println()
				fmt.Println(string(out))
			}

			if err != nil {
				return err
			}

			return nil
		},
	}
	state.PushUserData(&step)
	return 1
}
