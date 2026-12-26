package ozon

import "github.com/Shopify/go-lua"

func ExportCompileCommands(state *lua.State, exportCompileCommands *bool) int {
	*exportCompileCommands = true
	return 0
}
