package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	binariesDir := filepath.Join(os.Getenv("HOME"), ".scripts", "gorun-bin")

	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: gorun <file.go|directory> [program-args...]\n")
		os.Exit(1)
	}

	target := os.Args[1]
	progArgs := os.Args[2:]

	projDir, mainPkg, err := resolveModule(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to resolve module: %v\n", err)
		os.Exit(1)
	}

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

type fileSystem interface {
	Stat(name string) (os.FileInfo, error)
}

type osFS struct{}

func (osFS) Stat(name string) (os.FileInfo, error) {
	return os.Stat(name)
}

func resolveModule(target string) (modDir, relativePath string, err error) {
	return resolveModuleFS(osFS{}, target)
}

func resolveModuleFS(fs fileSystem, target string) (modDir, relativePath string, err error) {
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", "", fmt.Errorf("failed to get absolute path: %w", err)
	}

	info, err := fs.Stat(absTarget)
	if err != nil {
		return "", "", fmt.Errorf("failed to stat target: %w", err)
	}

	var pkgDir string
	if info.IsDir() {
		pkgDir = absTarget
	} else {
		if !strings.HasSuffix(absTarget, ".go") {
			return "", "", fmt.Errorf("target must be a .go file or directory")
		}
		pkgDir = filepath.Dir(absTarget)
	}

	modDir = pkgDir
	for {
		goModPath := filepath.Join(modDir, "go.mod")
		if _, err := fs.Stat(goModPath); err == nil {
			break
		}

		parent := filepath.Dir(modDir)
		if parent == modDir {
			return "", "", fmt.Errorf("go.mod not found in any parent directory")
		}
		modDir = parent
	}

	relativePath, err = filepath.Rel(modDir, pkgDir)
	if err != nil {
		return "", "", fmt.Errorf("failed to compute relative path: %w", err)
	}

	if relativePath == "." {
		relativePath = "./"
	} else {
		relativePath = "./" + relativePath
	}

	return modDir, relativePath, nil
}
