package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	errNotGoTarget = errors.New("target must be a .go file or directory")
	errNoGoMod     = errors.New("go.mod not found in any parent directory")
)

type resolved struct {
	moduleDir  string
	packageRel string
	binaryName string
}

func resolve(target, cwd string) (resolved, error) {
	absolute := target
	if !filepath.IsAbs(absolute) {
		absolute = filepath.Join(cwd, target)
	}
	absolute = filepath.Clean(absolute)

	info, err := os.Stat(absolute)
	if err != nil {
		return resolved{}, fmt.Errorf("failed to stat target: %w", err)
	}

	packageDir := absolute
	if !info.IsDir() {
		if !strings.HasSuffix(absolute, ".go") {
			return resolved{}, errNotGoTarget
		}
		packageDir = filepath.Dir(absolute)
	}

	moduleDir := packageDir
	for {
		if _, err := os.Stat(filepath.Join(moduleDir, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(moduleDir)
		if parent == moduleDir {
			return resolved{}, errNoGoMod
		}
		moduleDir = parent
	}

	relative, err := filepath.Rel(moduleDir, packageDir)
	if err != nil || relative == "." {
		relative = ""
	}

	return resolved{
		moduleDir:  moduleDir,
		packageRel: "./" + filepath.ToSlash(relative),
		binaryName: binaryName(moduleDir, relative),
	}, nil
}

func binaryName(moduleDir, relative string) string {
	name := filepath.Base(moduleDir)
	if name == "/" || name == "." || name == "" {
		name = "root"
	}
	var parts []string
	if relative != "" {
		parts = strings.Split(filepath.ToSlash(relative), "/")
	}
	if len(parts) > 0 && parts[0] == "cmd" {
		parts = parts[1:]
	}
	for _, part := range parts {
		name += "-" + part
	}
	return name
}
