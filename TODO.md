- [x] Parallell building
      - [x] Make statuses and compile_commands syncronized
      - [x] Make runDeps wait for running depencies to finish
      - [x] Rework dependency cycle detection

- [x] Serialized steps
      - [x] Add `serialized` field
      - [x] Make the routine spawner run serialized steps after spawning parallell ones

- [x] Add a steps dependencies to statuses
- [x] Forbid steps having the same name

- [ ] Documentation
      - [ ] Write a README

- [x] Compile commands
      - [x] Make `clean` delete them too

- [x] Custom toolchains
      - [x] Toolchain field for `compileBase`
      - [x] Make every compile step use the toolchain if not empty

- [x] Custom flags to `compileBase`
      - [x] Add `raw_flags`
      - [x] Add `libs`
      - [x] Add `lib_includes`

- [x] Remove targets since it's not ready yet

- [ ] Improve codebase
      - [ ] Comments
      - [x] Split every function in lua.go createOzonLib into a separate file

- [x] Lua Steps (Step that it's runner is a Lua function)
      - [x] Put a mutex on the Lua state
 
- [ ] Tests (AI can do this, fuck this shit...)