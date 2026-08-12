package main

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveModuleFS(t *testing.T) {
	t.Run("directory with go.mod in same dir", func(t *testing.T) {
		mfs := newMockFS()
		targetDir := "/home/user/project"
		mfs.addDir(targetDir)
		mfs.addFile(filepath.Join(targetDir, "go.mod"))
		mfs.addFile(filepath.Join(targetDir, "main.go"))

		modDir, relPath, err := resolveModuleFS(mfs, targetDir)
		require.NoError(t, err)
		assert.Equal(t, targetDir, modDir)
		assert.Equal(t, "./", relPath)
	})

	t.Run("directory with go.mod in parent", func(t *testing.T) {
		mfs := newMockFS()
		rootDir := "/home/user/project"
		cmdDir := filepath.Join(rootDir, "cmd", "app")
		mfs.addDir(cmdDir)
		mfs.addFile(filepath.Join(rootDir, "go.mod"))
		mfs.addFile(filepath.Join(cmdDir, "main.go"))

		modDir, relPath, err := resolveModuleFS(mfs, cmdDir)
		require.NoError(t, err)
		assert.Equal(t, rootDir, modDir)
		assert.Equal(t, "./cmd/app", relPath)
	})

	t.Run("go file with go.mod in parent", func(t *testing.T) {
		mfs := newMockFS()
		rootDir := "/home/user/project"
		cmdDir := filepath.Join(rootDir, "cmd", "tool")
		goFile := filepath.Join(cmdDir, "main.go")
		mfs.addFile(goFile)
		mfs.addFile(filepath.Join(rootDir, "go.mod"))

		modDir, relPath, err := resolveModuleFS(mfs, goFile)
		require.NoError(t, err)
		assert.Equal(t, rootDir, modDir)
		assert.Equal(t, "./cmd/tool", relPath)
	})

	t.Run("go.mod not found", func(t *testing.T) {
		mfs := newMockFS()
		targetDir := "/home/user/project"
		mfs.addDir(targetDir)

		_, _, err := resolveModuleFS(mfs, targetDir)
		assert.Error(t, err)
	})

	t.Run("target does not exist", func(t *testing.T) {
		mfs := newMockFS()

		_, _, err := resolveModuleFS(mfs, "/home/user/nonexistent")
		assert.Error(t, err)
	})

	t.Run("non-go file", func(t *testing.T) {
		mfs := newMockFS()
		rootDir := "/home/user/project"
		txtFile := filepath.Join(rootDir, "readme.txt")
		mfs.addFile(txtFile)
		mfs.addFile(filepath.Join(rootDir, "go.mod"))

		_, _, err := resolveModuleFS(mfs, txtFile)
		assert.Error(t, err)
	})
}

func TestResolveModuleFS_StatError(t *testing.T) {
	_, _, err := resolveModuleFS(failingFS{}, "/some/path")
	assert.Error(t, err)
}
