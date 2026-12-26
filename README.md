# ozon - Build C with Lua scripts
Ozon is a build system for C, written in Go. It uses Lua scripts to build the project.
Here's a tiny example of a game engine:

```lua
local kladdis = ozon.library{
    name      = "kladdis",
    sources   = ozon.add_source_dir("src"),

    includes  = { "include" },
    libs      = { "glfw", "vulkan" },

    linkage   = ozon.Dynamic
}

local test = ozon.executable{
    name         = "test",
    sources      = ozon.add_source_dir("test/src"),
    includes     = { "test/include", "include" },

    lib_includes = { "build" },
    libs         = { "kladdis" }
}

ozon.add_step(kladdis)
ozon.add_step(test)

ozon.add_step_dependency(test, kladdis)

```

## Installing

### Requirements
- Go compiler (^1.27.4)

You can install ozon by running:
```bash
go install github.com/khytryy/ozon@latest
```

## API
You can look at the API [here](docs/API.md)