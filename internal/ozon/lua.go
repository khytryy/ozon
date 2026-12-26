package ozon

import (
	"fmt"
	"sync"

	"github.com/Shopify/go-lua"
	"github.com/khytryy/ozon/internal/build"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

func Lua(state *lua.State, luaStepCounter int, luaLock *sync.Mutex) int {
	stepInfo := build.LuaToLuaStepInfo(state, luaStepCounter)

	// Increment the counter
	luaStepCounter++

	// Create a step and return it
	step := build.Step{
		Name: stepInfo.Name,
		Runner: func(progress *mpb.Progress) error {
			// Lock the Lua state
			luaLock.Lock()
			defer luaLock.Unlock()

			spinner := progress.AddSpinner(-1,
				mpb.BarRemoveOnComplete(),
				mpb.PrependDecorators(
					decor.Name(fmt.Sprintf("step %s: running lua function", stepInfo.Name)),
				),
			)

			defer spinner.SetTotal(-1, true)

			// Get the function from the registry to the top of the stack
			state.RawGetInt(lua.RegistryIndex, stepInfo.FunctionKey)

			// Call it
			err := state.ProtectedCall(0, 0, 0)
			return err
		},
	}

	state.PushUserData(&step)
	return 1
}
