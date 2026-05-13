package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type LocalAttachmentStorage struct {
	BaseDir string
}

func NewLocalAttachmentStorage(baseDir string) *LocalAttachmentStorage {
	return &LocalAttachmentStorage{BaseDir: baseDir}
}

func (s *LocalAttachmentStorage) Save(_ context.Context, key string, r io.Reader) error {
	path := filepath.Join(s.BaseDir, key)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("mkdir attachment dir: %w", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create attachment file: %w", err)
	}
	defer f.Close()
	if _, err := io.Copy(f, r); err != nil {
		return fmt.Errorf("write attachment file: %w", err)
	}
	return nil
}

func (s *LocalAttachmentStorage) Open(_ context.Context, key string) (io.ReadCloser, error) {
	path := filepath.Join(s.BaseDir, key)
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open attachment file: %w", err)
	}
	return f, nil
}

func (s *LocalAttachmentStorage) Delete(_ context.Context, key string) error {
	path := filepath.Join(s.BaseDir, key)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete attachment file: %w", err)
	}
	return nil
}
