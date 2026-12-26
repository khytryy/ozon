package ozon

import (
	"github.com/Shopify/go-lua"
	"github.com/khytryy/ozon/internal/build"
)

func AddStepDependency(state *lua.State) int {
	// Takes in 2 args: the step and the dependency
	stepOp := state.ToUserData(1)
	depOp := state.ToUserData(2)

	step, ok := (stepOp.(*build.Step))
	if !ok {
		lua.Errorf(state, "expected a step")
	}

	dep, ok := (depOp.(*build.Step))
	if !ok {
		lua.Errorf(state, "expected a step")
	}

	step.Dependencies = append(step.Dependencies, dep)
	return 0
}
