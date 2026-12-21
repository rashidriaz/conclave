package db

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

// extensionLibExt returns this platform's shared-library suffix for a
// Postgres extension.
func extensionLibExt() string {
	switch runtime.GOOS {
	case "windows":
		return "dll"
	case "darwin":
		return "dylib"
	default:
		return "so"
	}
}

// InstallExtension copies a CI-built pgvector release (vector.<so|dll|dylib>,
// vector.control, sql/*.sql, as produced by .github/workflows/pgvector-build.yml)
// from sourceDir into binariesPath's lib and share/extension directories, so
// CREATE EXTENSION vector works against this instance. Must be called after
// Start and before any migration that creates the extension.
func InstallExtension(binariesPath, sourceDir string) error {
	libName := "vector." + extensionLibExt()
	libDir := filepath.Join(binariesPath, "lib")
	shareExtDir := filepath.Join(binariesPath, "share", "extension")

	if err := os.MkdirAll(libDir, 0o755); err != nil {
		return fmt.Errorf("create lib dir: %w", err)
	}
	if err := os.MkdirAll(shareExtDir, 0o755); err != nil {
		return fmt.Errorf("create share/extension dir: %w", err)
	}

	if err := copyFile(filepath.Join(sourceDir, libName), filepath.Join(libDir, libName)); err != nil {
		return fmt.Errorf("install %s: %w", libName, err)
	}
	if err := copyFile(filepath.Join(sourceDir, "vector.control"), filepath.Join(shareExtDir, "vector.control")); err != nil {
		return fmt.Errorf("install vector.control: %w", err)
	}

	sqlFiles, err := filepath.Glob(filepath.Join(sourceDir, "sql", "*.sql"))
	if err != nil {
		return fmt.Errorf("glob sql files: %w", err)
	}
	for _, sqlFile := range sqlFiles {
		if err := copyFile(sqlFile, filepath.Join(shareExtDir, filepath.Base(sqlFile))); err != nil {
			return fmt.Errorf("install %s: %w", filepath.Base(sqlFile), err)
		}
	}

	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
