package ozon

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"sync/atomic"

	"github.com/Shopify/go-lua"
	"github.com/khytryy/ozon/internal/build"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

func optimizationToCMakeArg(opt *build.Optimize) string {
	if opt == nil {
		return "-DCMAKE_BUILD_TYPE=Debug"
	}

	switch *opt {
	case build.OptimizeDebug:
		return "-DCMAKE_BUILD_TYPE=Debug"
	case build.OptimizeReleaseFast:
		return "-DCMAKE_BUILD_TYPE=Release"
	case build.OptimizeReleaseSmall:
		return "-DCMAKE_BUILD_TYPE=MinSizeRel"
	}

	return ""
}

func CMake(state *lua.State) int {
	cmakeInfo := build.LuaToCMakeInfo(state)

	step := build.Step{
		Name: cmakeInfo.Name,
		Runner: func(progress *mpb.Progress) error {
			spinnerName := new(atomic.Value)
			spinnerName.Store(fmt.Sprintf("step %s ", cmakeInfo.Name))

			spinner := progress.AddSpinner(-1,
				mpb.BarRemoveOnComplete(),
				mpb.PrependDecorators(
					decor.Any(func(decor.Statistics) string {
						return spinnerName.Load().(string)
					}),
				),
			)

			defer spinner.SetTotal(-1, true)
			spinnerName.Store(fmt.Sprintf("step %s: configuring cmake %s", cmakeInfo.Name, cmakeInfo.Project))

			// Configure
			args := []string{
				"-S", cmakeInfo.Project,
				"-B", filepath.Join(".ozon", "cmake", cmakeInfo.Project),
				optimizationToCMakeArg(cmakeInfo.Opt),
			}
			args = append(args, cmakeInfo.Args...)

			cmd := exec.Command("cmake", args...)
			out, err := cmd.CombinedOutput()

			if len(out) != 0 {
				fmt.Println()
				fmt.Println(string(out))
			}

			if err != nil {
				return err
			}

			// Build
			spinnerName.Store(fmt.Sprintf("step %s: building cmake %s", cmakeInfo.Name, cmakeInfo.Project))

			cmd = exec.Command("cmake", "--build", filepath.Join(".ozon", "cmake", cmakeInfo.Project), "-j")
			out, err = cmd.CombinedOutput()

			if len(out) != 0 {
				fmt.Println()
				fmt.Println(string(out))
			}

			if err != nil {
				return err
			}

			if cmakeInfo.Install {
				cmd = exec.Command("sudo", "cmake", "--install", filepath.Join(".ozon", "cmake", cmakeInfo.Project))
				out, err = cmd.CombinedOutput()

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
