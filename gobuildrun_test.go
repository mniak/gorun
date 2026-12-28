package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	goMod      = "module fixture\n\ngo 1.21\n"
	mainGo     = "package main\n\nfunc main() {}\n"
	brokenMain = "package main\n\nfunc main() {\n\tnope()\n}\n"
)

func writeFile(t *testing.T, root, relative, contents string) string {
	t.Helper()
	path := filepath.Join(root, relative)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(contents), 0o644))
	return path
}

func TestResolve(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "go.mod", goMod)
	writeFile(t, root, "main.go", mainGo)
	file := writeFile(t, root, "cmd/app/main.go", mainGo)
	app := filepath.Dir(file)

	cases := []struct {
		name, target, cwd, pkg string
	}{
		{"module dir", root, root, "./"},
		{"package dir", app, root, "./cmd/app"},
		{"go file", file, root, "./cmd/app"},
		{"relative from module", "cmd/app", root, "./cmd/app"},
		{"relative dot", ".", app, "./cmd/app"},
		{"relative parent", "../..", app, "./"},
		{"messy", filepath.Join(root, "ghost", "..", "cmd", ".", "app") + "/", root, "./cmd/app"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := resolve(tc.target, tc.cwd)
			require.NoError(t, err)
			assert.Equal(t, root, res.moduleDir)
			assert.Equal(t, tc.pkg, res.packageRel)
		})
	}
}

func TestResolveErrors(t *testing.T) {
	dir := t.TempDir()
	_, err := resolve(dir, dir)
	assert.ErrorIs(t, err, errNoGoMod)

	_, err = resolve(filepath.Join(dir, "nope"), dir)
	assert.ErrorContains(t, err, "failed to stat target: ")

	writeFile(t, dir, "go.mod", goMod)
	txt := writeFile(t, dir, "readme.txt", "hello\n")
	_, err = resolve(txt, dir)
	assert.ErrorIs(t, err, errNotGoTarget)

	_, err = resolve(filepath.Join(txt, "child"), dir)
	assert.ErrorContains(t, err, "failed to stat target: ")
}

func TestBinaryName(t *testing.T) {
	cases := []struct{ module, relative, expected string }{
		{"/p/worktools", "cmd/hex", "worktools-hex"},
		{"/p/hsmx", "cmd/send", "hsmx-send"},
		{"/p/krypton", "cmd", "krypton"},
		{"/p/bench", "", "bench"},
		{"/p/foo", "cmd/a/b", "foo-a-b"},
		{"/p/foo", "internal/tools/x", "foo-internal-tools-x"},
		{"/p/foo", "tools/cmd", "foo-tools-cmd"},
		{"/", "", "root"},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.expected, binaryName(tc.module, tc.relative), tc.module+" + "+tc.relative)
	}
}

func TestBuild(t *testing.T) {
	t.Run("installs and replaces", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, dir, "go.mod", goMod)
		writeFile(t, dir, "main.go", mainGo)
		output := writeFile(t, dir, "out/fixture", "previous")

		require.Nil(t, build(dir, "./", output))

		data, err := os.ReadFile(output)
		require.NoError(t, err)
		assert.NotEqual(t, "previous", string(data))
		assertEntries(t, filepath.Join(dir, "out"), "fixture")
	})

	t.Run("failure keeps previous", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, dir, "go.mod", goMod)
		writeFile(t, dir, "main.go", brokenMain)
		output := writeFile(t, dir, "out/fixture", "previous")

		failure := build(dir, "./", output)

		require.NotNil(t, failure)
		assert.Equal(t, "exit status 1", failure.reason)
		assert.Equal(t, 1, failure.exitCode)
		data, err := os.ReadFile(output)
		require.NoError(t, err)
		assert.Equal(t, "previous", string(data))
		assertEntries(t, filepath.Join(dir, "out"), "fixture")
	})
}

func assertEntries(t *testing.T, dir string, expected ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	assert.Equal(t, expected, names)
}
