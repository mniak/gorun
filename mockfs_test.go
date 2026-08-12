package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

type mockFS struct {
	files map[string]bool
	dirs  map[string]bool
}

func newMockFS() *mockFS {
	return &mockFS{
		files: make(map[string]bool),
		dirs:  make(map[string]bool),
	}
}

func (m *mockFS) addFile(path string) {
	m.files[filepath.Clean(path)] = true
}

func (m *mockFS) addDir(path string) {
	m.dirs[filepath.Clean(path)] = true
}

func (m *mockFS) Stat(name string) (os.FileInfo, error) {
	clean := filepath.Clean(name)
	if m.dirs[clean] {
		return &mockFileInfo{name: filepath.Base(clean), isDir: true}, nil
	}
	if m.files[clean] {
		return &mockFileInfo{name: filepath.Base(clean), isDir: false}, nil
	}
	return nil, fs.ErrNotExist
}

type mockFileInfo struct {
	name  string
	isDir bool
}

func (m *mockFileInfo) Name() string       { return m.name }
func (m *mockFileInfo) Size() int64        { return 0 }
func (m *mockFileInfo) Mode() fs.FileMode  { return 0 }
func (m *mockFileInfo) ModTime() time.Time { return time.Time{} }
func (m *mockFileInfo) IsDir() bool        { return m.isDir }
func (m *mockFileInfo) Sys() any           { return nil }

type failingFS struct{}

func (failingFS) Stat(name string) (os.FileInfo, error) {
	return nil, errors.New("stat failed")
}
