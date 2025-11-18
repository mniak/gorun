package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	binariesDir := filepath.Join(os.Getenv("HOME"), ".scripts", "gorun-bin")

	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: gorun <project-dir> <main-package> [program-args...]\n")
		os.Exit(1)
	}

	projDir := os.Args[1]
	mainPkg := os.Args[2]
	progArgs := os.Args[3:]

	programName := filepath.Base(projDir)
	outputPath := filepath.Join(binariesDir, programName)

	if err := os.MkdirAll(binariesDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create target dir: %v\n", err)
		os.Exit(1)
	}

	_ = build(projDir, mainPkg, outputPath)

	if err := os.Chmod(outputPath, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to chmod: %v\n", err)
		os.Exit(1)
	}

	if err := run(outputPath, progArgs); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		} else {
			fmt.Fprintf(os.Stderr, "Failed to run program: %v\n", err)
			os.Exit(1)
		}
	}
}

func build(projectDir, mainPkg, outputDir string) error {
	cmdBuild := exec.Command("go", "build", "-o", outputDir, mainPkg)
	cmdBuild.Dir = projectDir
	cmdBuild.Stdout = os.Stderr
	cmdBuild.Stderr = os.Stderr
	return cmdBuild.Run()
}

func run(targetPath string, progArgs []string) error {
	cmdRun := exec.Command(targetPath, progArgs...)
	cmdRun.Stdout = os.Stdout
	cmdRun.Stderr = os.Stderr
	cmdRun.Stdin = os.Stdin
	return cmdRun.Run()
}
