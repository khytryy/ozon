# ozon API

## Table of contents
1. [add_source_dir](#add_source_dir)
2. [add_step_dependency](#add_step_dependency)
3. [add_step](#add_step)
4. [optimization](#optimization)
5. [linkage](#linkage)
6. [os](#os)
7. [cmake](#cmake)
8. [compile](#compile)
9. [executable](#executable)
10. [export_compile_commands](#export_compile_commands)
11. [fetch_git](#fetch_git)
12. [flag](#flag)
13. [option](#option)
14. [is_unix](#is_unix)
15. [library](#library)
16. [lua](#lua)

## add_source_dir
Syntax:
```lua
local sources = ozon.add_source_dir(folder)

```

Takes in a `folder` as a string and returns an array of every C source in that folder + its subfolders.

## add_step_dependency
Syntax:
```lua
ozon.add_step_dependency(step, dependency)

```

Takes in a step and another step as `dependency` and adds the dependency to `step`.

## add_step
Syntax:
```lua
ozon.add_step(step)

```

Takes in a step and adds it to the build graph.

## optimization
An enum consisting of:

- `ozon.Debug`
- `ozon.ReleaseSmall`
- `ozon.ReleaseFast`

## linkage
An enum consisting of:

- `ozon.Dynamic`
- `ozon.Static`

## os
```lua
ozon.os
```

A string which contains the contents of GOOS.

## cmake
Syntax:
```lua
local step = ozon.cmake{
    name = name,
    project = project,
    args = {},
    install = install
}

```

_Fields marked with * are mandatory_
Takes in a table with the following fields:

    - `name`*: Name of the step, string
    - `serialize`: If the step should run serialized, bool, defaults to false
    - `project`*: CMake project name, string
    - `optimize`: [optimization](#optimization), defaults to `ozon.Debug`
    - `args`*: CMake build arguments, string table
    - `install`: Should run `cmake --install` after building, bool, defaults to false

and returns a step that configures, builds and optionally installs the CMake project specified.

## compile
Syntax:
```lua
local step = ozon.compile{
    name = name,
    serialize = serialize,
    sources = {},
    includes = {},
    optimize = optimize,
    toolchain = toolchain,
    libs = {},
    lib_includes = {},
    raw_flags = {}
}

```

_Fields marked with * are mandatory_
Takes in a table with the following fields:

    - `name`*: Name of the step, string
    - `serialize`: If the step should run serialized, bool, defaults to false
    - `sources`*: Source files, string table
    - `includes`: Include folders, string table
    - `optimize`: [optimization](#optimization), defaults to `ozon.Debug`
    - `toolchain`: Toolchain to use (for example `x86_64-elf-gcc`), string, defaults to "cc"
    - `libs`: Libraries to link, string table
    - `lib_includes`: Directories where the compiler can find the libraries, string table
    - `raw_flags`: Raw flags for the compiler, string table

and returns a step that compiles all of the sources into object files.

## executable
Syntax:
```lua
local step = ozon.executable{
    name = name,
    serialize = serialize,
    sources = {},
    includes = {},
    optimize = optimize,
    toolchain = toolchain,
    libs = {},
    lib_includes = {},
    raw_flags = {}
}

```

_Fields marked with * are mandatory_
Takes in a table with the following fields:

    - `name`*: Name of the step, string
    - `serialize`: If the step should run serialized, bool, defaults to false
    - `sources`*: Source files, string table
    - `includes`: Include folders, string table
    - `optimize`: [optimization](#optimization), defaults to `ozon.Debug`
    - `toolchain`: Toolchain to use (for example `x86_64-elf-gcc`), string, defaults to "cc"
    - `libs`: Libraries to link, string table
    - `lib_includes`: Directories where the compiler can find the libraries, string table
    - `raw_flags`: Raw flags for the compiler, string table

and returns a step that compiles all of the sources into object files and then links everything into an executable with the step's name under `build/`.

## export_compile_commands
Syntax:
```lua
ozon.export_compile_commands()

```

Makes every compile step export compile_commands.json for clangd.

## fetch_git
Syntax:
```lua
local step = ozon.fetch_git{
    name = name,
    serialize = serialize,
    repo = repo,
    commit = commit,
    shallow = shallow
}

```

_Fields marked with * are mandatory_
Takes in a table with the following fields:

    - `name`*: Name of the step, string
    - `serialize`: If the step should run serialized, bool, defaults to false
    - `repo`*: Repo link, string
    - `commit`: Commit hash, string
    - `shallow`: Basically `--depth 1`, bool, defaults to false

and returns a step that git clones the specified repo into a directory which name is the repo's name. Commit hashes must contain 4 to 64 hexadecimal characters.
When `commit` and `shallow` are both set, ozon initializes a repository, adds the specified repo as `origin`, performs a shallow fetch of the commit, and checks out `FETCH_HEAD`.

## flag
Syntax:
```lua
local exists = ozon.flag(flag, default)

```

Takes in a flag name without the `--` prefix as a string and an optional default. If the flag exists returns true, if not, returns default if exists. Else returns false

## option
Syntax:
```lua
local value = ozon.option(flag, default)

```

Takes in a flag name without the `--` prefix as a string and an optional default. If the flag exists returns the flag's value, if not, returns default if exists. Else returns `nil`

## is_unix
Syntax:
```lua
local unix = ozon.is_unix()

```

Returns a bool if the current OS is unix-like.

## library
Syntax:
```lua
local step = ozon.library{
    name = name,
    serialize = serialize,
    sources = {},
    includes = {},
    optimize = optimize,
    toolchain = toolchain,
    libs = {},
    lib_includes = {},
    raw_flags = {},
    linkage = linkage
}

```

_Fields marked with * are mandatory_
Takes in a table with the following fields:

    - `name`*: Name of the step, string
    - `serialize`: If the step should run serialized, bool, defaults to false
    - `sources`*: Source files, string table
    - `includes`: Include folders, string table
    - `optimize`: [optimization](#optimization), defaults to `ozon.Debug`
    - `toolchain`: Toolchain to use (for example `x86_64-elf-gcc`), string, defaults to "cc"
    - `libs`: Libraries to link, string table
    - `lib_includes`: Directories where the compiler can find the libraries, string table
    - `raw_flags`: Raw flags for the compiler, string table
    - `linkage`*: [linkage](#linkage)

and returns a step that compiles all of the sources and creates a library with the specified linkage.

## lua
Syntax:
```lua
local step = ozon.lua{
    name = name,
    serialize = serialize,
    func = function()
        -- ...
    end
}

```

_Fields marked with * are mandatory_
Takes in a table with the following fields:

    - `name`*: Name of the step, string
    - `serialize`: If the step should run serialized, bool, defaults to false
    - `func`*: The Lua function the step will call, function

and returns a step whose runner is a Lua function.