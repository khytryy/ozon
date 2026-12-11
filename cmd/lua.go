package cmd

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Shopify/go-lua"
	"github.com/khytryy/ozon/internal/build"
)

func createOzonLib(state *lua.State) {
	lua.NewLibrary(state, []lua.RegistryFunction{
		{
			Name: "add_source_dir",
			Function: func(state *lua.State) int {
				folder := lua.CheckString(state, 1)
				var sources []string

				err := filepath.WalkDir(filepath.Join(dir, folder), func(path string, d fs.DirEntry, err error) error {
					if err != nil {
						return err
					}

					if !d.IsDir() && filepath.Ext(path) == ".c" {
						sources = append(sources, build.CleanRel(path, dir))
					}

					return nil
				})

				if err != nil {
					fmt.Printf("ozon: error: WalkDir: %v\n", err)
					os.Exit(1)
				}

				state.CreateTable(len(sources), 0)
				for i, src := range sources {
					state.PushString(src)
					state.RawSetInt(-2, i+1)
				}
				return 1
			},
		},
		{
			Name: "compile",
			Function: func(state *lua.State) int {
				execInfo := build.LuaToExecInfo(state)

				optimize := build.OptimizeDebug
				if execInfo.Opt != nil {
					optimize = *execInfo.Opt
				}

				step := build.Step{
					Name: execInfo.Name,
					Runner: func() error {
						spinner.Suffix(fmt.Sprintf(" running step %s", execInfo.Name))
						spinner.Start()

						defer spinner.StopFail()

						var rebuildSources []string

						for _, src := range execInfo.Sources {
							ok, err := build.NeedsRebuilding(dir, src)
							if err != nil {
								return err
							}

							if ok {
								rebuildSources = append(rebuildSources, src)
							}
						}

						var includeFlags []string
						for _, inc := range execInfo.Includes {
							includeFlags = append(includeFlags, "-I"+filepath.Join(dir, inc))
						}

						for _, src := range rebuildSources {
							spinner.Pause()
							spinner.Message(src + "\n")
							spinner.Unpause()

							ext := filepath.Ext(src)

							srcPath := filepath.Join(dir, src)
							objPath := filepath.Join(dir, "build", strings.TrimSuffix(src, ext)+".o")

							err := os.MkdirAll(filepath.Dir(objPath), 0755)
							if err != nil {
								return err
							}

							cmd := []string{"-c", srcPath, "-o", objPath}
							cmd = append(cmd, includeFlags...)

							switch optimize {
							case build.OptimizeDebug:
								cmd = append(cmd, "-O0", "-g")
							case build.OptimizeReleaseFast:
								cmd = append(cmd, "-O2", "-DNDEBUG")
							case build.OptimizeReleaseSmall:
								cmd = append(cmd, "-Os", "-DNDEBUG")
							default:
								return fmt.Errorf("unknown optimization flag")
							}

							ccCmd := exec.Command("cc", cmd...)

							out, err := ccCmd.CombinedOutput()

							if len(out) != 0 {
								fmt.Println()
								fmt.Println(string(out))
							}

							if err != nil {
								return err
							}

							err = build.SaveTimestamp(dir, src)
							if err != nil {
								return err
							}
						}

						spinner.Stop()
						return nil
					},
				}

				state.PushUserData(step)
				return 1
			},
		},
		{
			Name: "executable",
			Function: func(state *lua.State) int {
				execInfo := build.LuaToExecInfo(state)

				optimize := build.OptimizeDebug
				if execInfo.Opt != nil {
					optimize = *execInfo.Opt
				}

				step := build.Step{
					Name: execInfo.Name,
					Runner: func() error {
						spinner.Suffix(fmt.Sprintf(" running step %s", execInfo.Name))
						spinner.Start()

						defer spinner.StopFail()

						var rebuildSources []string

						for _, src := range execInfo.Sources {
							ok, err := build.NeedsRebuilding(dir, src)
							if err != nil {
								return err
							}

							if ok {
								rebuildSources = append(rebuildSources, src)
							}
						}

						var includeFlags []string
						for _, inc := range execInfo.Includes {
							includeFlags = append(includeFlags, "-I"+filepath.Join(dir, inc))
						}

						for _, src := range rebuildSources {
							spinner.Pause()
							spinner.Message(src)
							spinner.Unpause()

							time.Sleep(1 * time.Second)

							ext := filepath.Ext(src)

							srcPath := filepath.Join(dir, src)
							objPath := filepath.Join(dir, "build", strings.TrimSuffix(src, ext)+".o")

							err := os.MkdirAll(filepath.Dir(objPath), 0755)
							if err != nil {
								return err
							}

							cmd := []string{"-c", srcPath, "-o", objPath}
							cmd = append(cmd, includeFlags...)

							switch optimize {
							case build.OptimizeDebug:
								cmd = append(cmd, "-O0", "-g")
							case build.OptimizeReleaseFast:
								cmd = append(cmd, "-O2", "-DNDEBUG")
							case build.OptimizeReleaseSmall:
								cmd = append(cmd, "-Os", "-DNDEBUG")
							default:
								return fmt.Errorf("unknown optimization flag")
							}

							ccCmd := exec.Command("cc", cmd...)

							out, err := ccCmd.CombinedOutput()

							if len(out) != 0 {
								fmt.Println()
								fmt.Println(string(out))
							}

							if err != nil {
								return err
							}

							err = build.SaveTimestamp(dir, src)
							if err != nil {
								return err
							}
						}

						cmd := []string{}

						for _, src := range rebuildSources {
							ext := filepath.Ext(src)
							objPath := filepath.Join(dir, "build", strings.TrimSuffix(src, ext)+".o")

							cmd = append(cmd, objPath)
						}

						cmd = append(cmd, "-o")
						cmd = append(cmd, filepath.Join(dir, "build", execInfo.Name))

						linkCmd := exec.Command("cc", cmd...)
						out, err := linkCmd.CombinedOutput()

						if len(out) != 0 {
							fmt.Println(string(out))
						}

						if err != nil {
							return err
						}

						spinner.Stop()

						return nil
					},
				}

				state.PushUserData(step)
				return 1
			},
		},
		{
			Name: "add_step",
			Function: func(state *lua.State) int {
				stepOp := state.ToUserData(1)

				step, ok := (stepOp.(build.Step))
				if !ok {
					lua.Errorf(state, "expected a step")
				}

				graph.Steps = append(graph.Steps, step)
				return 0
			},
		},
	})

	state.SetGlobal("ozon")
}
