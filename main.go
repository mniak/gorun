package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"worktools/pkg/cli"
)

func main() {
	if len(os.Args) < 2 {
		cli.Fail("Usage: gorun <file.go|directory> [program-args...]")
	}
	target := os.Args[1]
	programArgs := os.Args[2:]

	home := os.Getenv("HOME")
	if home == "" {
		cli.Fail("Failed to locate home directory: HOME is not set")
	}

	cwd, err := os.Getwd()
	cli.FailErrMsg(err, "Failed to resolve module: failed to get absolute path")

	res, err := resolve(target, cwd)
	cli.FailErrMsg(err, "Failed to resolve module")

	binariesDir := filepath.Join(home, ".scripts", "gorun-bin")
	cli.FailErrMsg(os.MkdirAll(binariesDir, 0o755), "Failed to create target dir")
	output := filepath.Join(binariesDir, res.binaryName)

	if failure := build(res.moduleDir, res.packageRel, output); failure != nil {
		if info, err := os.Stat(output); err != nil || !info.Mode().IsRegular() {
			fmt.Fprintf(os.Stderr, "gorun: build failed (%s); no previous build to run\n", failure.reason)
			code := failure.exitCode
			if code < 1 || code > 255 {
				code = 1
			}
			os.Exit(code)
		}
		fmt.Fprintf(os.Stderr, "gorun: build failed (%s); running the last successful build: %s\n", failure.reason, output)
	}

	argv := append([]string{output}, programArgs...)
	cli.FailErrMsg(syscall.Exec(output, argv, os.Environ()), "Failed to run program")
}
