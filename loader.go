package main

import (
	"path/filepath"
)

func FindTodoFiles(dir string) ([]string, error) {
	return filepath.Glob(filepath.Join(dir, "*.todo"))
}
