package ozon

import (
	"strings"

	"github.com/Shopify/go-lua"
)

type ParsedArgs struct {
	opts       map[string]string // "release" -> "", "target" -> "arm"
	positional []string
}

func ParseExtraArgs(args []string) ParsedArgs {
	p := ParsedArgs{
		opts: map[string]string{},
	}

	for _, a := range args {
		if !strings.HasPrefix(a, "--") || a == "--" {
			p.positional = append(p.positional, a)
			continue
		}
		name, val, _ := strings.Cut(strings.TrimPrefix(a, "--"), "=")
		p.opts[name] = val
	}
	return p
}

func Flag(state *lua.State, parsed ParsedArgs) int {
	f := lua.CheckString(state, 1)

	_, ok := parsed.opts[f]
	if !ok && !state.IsNoneOrNil(2) {
		state.PushBoolean(state.ToBoolean(2))
		return 1
	}

	state.PushBoolean(ok)
	return 1
}

func Option(state *lua.State, parsed ParsedArgs) int {
	name := lua.CheckString(state, 1)
	val, ok := parsed.opts[name]

	if ok && val != "" {
		state.PushString(val)
	} else if state.IsNoneOrNil(2) {
		state.PushNil()
	} else {
		state.PushValue(2)
	}

	return 1
}
