package cmd

import (
	"fmt"
	"slices"

	"github.com/khytryy/ozon/internal/build"
	"github.com/vbauerster/mpb/v8"
)

func runStep(prog *mpb.Progress, statuses *build.StepStatuses, step build.Step, stack []string) error {
	statuses.Mu.Lock()
	status, ok := statuses.Statuses[step.Name]
	statuses.Mu.Unlock()

	if !ok {
		return fmt.Errorf("step %s is not registered", step.Name)
	}

	// Check for dependency cycle by walking through the stack
	if slices.Contains(stack, step.Name) {
		return fmt.Errorf("%s has a dependency cycle", step.Name)
	}

	switch status.Status {
	case build.StepCompleted:
		return nil
	case build.StepRunning:
		// Wait for the status to get completed and exit
		<-status.Done
		return nil
	}

	status.Mu.Lock()
	status.Status = build.StepRunning
	status.Mu.Unlock()

	stack = append(stack, step.Name)

	for _, dep := range step.Dependencies {
		if dep == nil {
			statuses.Mu.Lock()
			delete(statuses.Statuses, step.Name)
			statuses.Mu.Unlock()

			return fmt.Errorf("step %q has a nil dependency", step.Name)
		}

		// Man I love recursion...
		err := runStep(prog, statuses, *dep, stack)
		if err != nil {
			statuses.Mu.Lock()
			delete(statuses.Statuses, step.Name)
			statuses.Mu.Unlock()

			return err
		}
	}

	// Wait for the step's dependencies
	for _, dep := range step.Dependencies {
		depStatus, ok := statuses.Statuses[dep.Name]
		if !ok {
			return fmt.Errorf("dependency %s is not registered", dep.Name)
		}

		<-depStatus.Done
	}

	status.Mu.Lock()
	err := step.Runner(prog)
	status.Mu.Unlock()

	if err != nil {
		statuses.Mu.Lock()
		delete(statuses.Statuses, step.Name)
		statuses.Mu.Unlock()

		return err
	}

	// Update the status and close the done channel for it
	status.Mu.Lock()

	status.Status = build.StepCompleted
	close(status.Done)

	status.Mu.Unlock()
	return nil
}
