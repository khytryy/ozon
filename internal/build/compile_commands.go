package build

type CompileCommand struct {
	Directory string   `json:"directory"`
	Arguments []string `json:"arguments,omitempty"`
	File      string   `json:"file"`
	Command   string   `json:"command,omitempty"`
}

type CompileCommands []CompileCommand
