package cache

import (
	"io/fs"
	"os"
)

type FileSystem interface {
	MkdirAll(path string, perm fs.FileMode) error
	ReadDir(name string) ([]fs.DirEntry, error)
	ReadFile(name string) ([]byte, error)
	Remove(name string) error
	WriteFile(name string, data []byte, perm fs.FileMode) error
}

type LocalFileSystem struct {
}

func (l *LocalFileSystem) MkdirAll(path string, perm fs.FileMode) error {
	return os.MkdirAll(path, perm)
}

func (l *LocalFileSystem) ReadDir(name string) ([]fs.DirEntry, error) {
	return os.ReadDir(name)
}

func (l *LocalFileSystem) ReadFile(name string) ([]byte, error) {
	return os.ReadFile(name)
}

func (l *LocalFileSystem) Remove(name string) error {
	return os.Remove(name)
}

func (l *LocalFileSystem) WriteFile(name string, data []byte, perm fs.FileMode) error {
	return os.WriteFile(name, data, perm)
}
