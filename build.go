package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

type buildFailure struct {
	reason   string
	exitCode int
}

func (f *buildFailure) Error() string {
	return f.reason
}

func build(moduleDir, packageRel, output string) *buildFailure {
	temporary := filepath.Join(filepath.Dir(output), fmt.Sprintf(".%s.%d.tmp", filepath.Base(output), os.Getpid()))
	failure := compile(moduleDir, packageRel, temporary)
	if failure == nil {
		if err := os.Rename(temporary, output); err != nil {
			failure = &buildFailure{reason: fmt.Sprintf("failed to install binary: %v", err), exitCode: -1}
		}
	}
	if failure != nil {
		os.Remove(temporary)
	}
	return failure
}

func compile(moduleDir, packageRel, temporary string) *buildFailure {
	cmd := exec.Command("go", "build", "-o", temporary, packageRel)
	cmd.Dir = moduleDir
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if err == nil {
		return nil
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return &buildFailure{reason: fmt.Sprintf("failed to run go: %v", err), exitCode: -1}
	}
	if status, ok := exitErr.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return &buildFailure{reason: fmt.Sprintf("terminated by signal %d", int(status.Signal())), exitCode: -1}
	}
	return &buildFailure{reason: fmt.Sprintf("exit status %d", exitErr.ExitCode()), exitCode: exitErr.ExitCode()}
}
