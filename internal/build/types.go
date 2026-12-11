package build

type Optimize int

const (
	OptimizeDebug Optimize = iota
	OptimizeReleaseSmall
	OptimizeReleaseFast
)

type ExecInfo struct {
	Name     string
	Sources  []string
	Includes []string
	Opt      *Optimize
}

type Step struct {
	Name         string
	Dependencies []*Step

	Runner func() error
}

type Graph struct {
	Steps []Step
}
