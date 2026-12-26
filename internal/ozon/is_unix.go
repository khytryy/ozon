package ozon

import (
	"runtime"

	"github.com/Shopify/go-lua"
)

func IsUnix(state *lua.State) int {
	switch runtime.GOOS {
	case "aix", "android", "darwin", "dragonfly", "freebsd", "hurd",
		"illumos", "ios", "linux", "netbsd", "openbsd", "solaris":
		state.PushBoolean(true)
	default:
		state.PushBoolean(false)
	}

	return 1
}
