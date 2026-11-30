package main

import (
	"fmt"
	"os"
)

type fileBackend struct {
	path string
}

func newFile(options map[string]any) (Backend, error) {
	path, ok := options["path"].(string)
	if !ok || path == "" {
		return nil, fmt.Errorf("file: 'path' option required")
	}
	return &fileBackend{path: path}, nil
}

func (f *fileBackend) Scan() ([]byte, error) {
	return os.ReadFile(f.path)
}
