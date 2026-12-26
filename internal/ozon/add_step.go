package ozon

import (
	"github.com/Shopify/go-lua"
	"github.com/khytryy/ozon/internal/build"
)

func AddStep(state *lua.State, graph *build.Graph) int {
	stepOp := state.ToUserData(1)

	step, ok := (stepOp.(*build.Step))
	if !ok {
		lua.Errorf(state, "expected a step")
	}

	graph.Steps = append(graph.Steps, step)
	return 0
}
