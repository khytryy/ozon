package build

import (
	"sync"

	"github.com/vbauerster/mpb/v8"
)

type Optimize int

const (
	OptimizeDebug Optimize = iota
	OptimizeReleaseSmall
	OptimizeReleaseFast
)

type Linkage int

const (
	LinkageDynamic Linkage = iota
	LinkageStatic
)

type CpuType int

const (
	CpuTypeX86_64 CpuType = iota
)

type OsType int

const (
	OsTypeFreestanding OsType = iota
	OsTypeWindows
	OsTypeLinux
)

type AbiType int

const (
	AbiTypeNone AbiType = iota
	AbiTypeGnu
)

type stepBase struct {
	Name      string
	Serialize bool
}

type Target struct {
	Cpu CpuType
	Os  OsType
	Abi AbiType
}

type compileBase struct {
	Sources  []string
	Includes []string
	Opt      *Optimize

	Toolchain string

	Libs        []string
	LibIncludes []string

	RawFlags []string
}

type ExecInfo struct {
	stepBase
	compileBase
}

type GitTag struct {
	Tag    string
	Commit string
}

type FetchGitInfo struct {
	stepBase
	Repo    string
	Tag     GitTag
	Shallow bool
}

type LibInfo struct {
	stepBase
	compileBase

	Link Linkage
}

type LuaStepInfo struct {
	stepBase
	FunctionKey int
}

type CmakeInfo struct {
	stepBase
	Project string
	Opt     *Optimize
	Args    []string
	Install bool
}

type Step struct {
	stepBase
	Dependencies []*Step

	Runner func(*mpb.Progress) error
}

type Graph struct {
	Steps []*Step
}

type StepStatusType int

const (
	StepRunning StepStatusType = iota + 1
	StepCompleted
)

type StepStatus struct {
	Mu     sync.Mutex
	Status StepStatusType

	// Bool doesn't mean anything, since reading from the channel will block
	// until a value is send through. So it's pretty much useless
	Done chan bool
}

type StepStatuses struct {
	Statuses map[string]*StepStatus
	Mu       sync.Mutex
}

type StepRunnerError struct {
	Name  string
	Error error
}
