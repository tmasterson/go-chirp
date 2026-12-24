package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

func AtomicWrite(path string, data []byte, backup bool) error {
	dir := filepath.Dir(path)
	temp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temporary output: %w", err)
	}
	tempName := temp.Name()
	cleanup := func() {
		_ = temp.Close()
		_ = os.Remove(tempName)
	}
	defer cleanup()
	if err := temp.Chmod(0o644); err != nil {
		return fmt.Errorf("set temporary output mode: %w", err)
	}
	if _, err := temp.Write(data); err != nil {
		return fmt.Errorf("write temporary output: %w", err)
	}
	if err := temp.Sync(); err != nil {
		return fmt.Errorf("sync temporary output: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close temporary output: %w", err)
	}
	if backup {
		if _, err := os.Stat(path); err == nil {
			if err := os.Rename(path, path+".bak"); err != nil {
				return fmt.Errorf("create backup: %w", err)
			}
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("inspect output: %w", err)
		}
	}
	if err := os.Rename(tempName, path); err != nil {
		return fmt.Errorf("install output: %w", err)
	}
	return nil
}
