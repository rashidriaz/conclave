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

// extensionDirs returns binariesPath's actual lib and share/extension
// directories. zonkyio/embedded-postgres-binaries, which this project's
// Postgres library downloads, packages Linux and macOS under
// lib/postgresql and share/postgresql/extension, but Windows flat as lib
// and share/extension. Rather than hardcode that per OS, it checks what
// Start actually extracted, since a wrong guess here means InstallExtension
// reports success while CREATE EXTENSION still fails to find the files.
func extensionDirs(binariesPath string) (libDir, shareExtDir string) {
	nestedLib := filepath.Join(binariesPath, "lib", "postgresql")
	nestedShare := filepath.Join(binariesPath, "share", "postgresql", "extension")
	if info, err := os.Stat(nestedLib); err == nil && info.IsDir() {
		return nestedLib, nestedShare
	}
	return filepath.Join(binariesPath, "lib"), filepath.Join(binariesPath, "share", "extension")
}

// InstallExtension copies a CI-built pgvector release (vector.<so|dll|dylib>,
// vector.control, sql/*.sql, as produced by .github/workflows/pgvector-build.yml)
// from sourceDir into binariesPath's extension directories (see
// extensionDirs), so CREATE EXTENSION vector works against this instance.
// Must be called after Start and before any migration that creates the
// extension.
func InstallExtension(binariesPath, sourceDir string) error {
	libName := "vector." + extensionLibExt()
	libDir, shareExtDir := extensionDirs(binariesPath)

	// Validate the whole source bundle before copying anything, so a
	// missing file can't leave a mix of old and new extension versions
	// (e.g. a new library with no matching SQL files) installed.
	libSrc := filepath.Join(sourceDir, libName)
	if _, err := os.Stat(libSrc); err != nil {
		return fmt.Errorf("source %s: %w", libSrc, err)
	}
	controlSrc := filepath.Join(sourceDir, "vector.control")
	if _, err := os.Stat(controlSrc); err != nil {
		return fmt.Errorf("source %s: %w", controlSrc, err)
	}
	sqlFiles, err := filepath.Glob(filepath.Join(sourceDir, "sql", "*.sql"))
	if err != nil {
		return fmt.Errorf("glob sql files: %w", err)
	}
	if len(sqlFiles) == 0 {
		return fmt.Errorf("no sql files found in %s", filepath.Join(sourceDir, "sql"))
	}

	if err := os.MkdirAll(libDir, 0o755); err != nil {
		return fmt.Errorf("create lib dir: %w", err)
	}
	if err := os.MkdirAll(shareExtDir, 0o755); err != nil {
		return fmt.Errorf("create share/extension dir: %w", err)
	}

	if err := copyFile(libSrc, filepath.Join(libDir, libName)); err != nil {
		return fmt.Errorf("install %s: %w", libName, err)
	}
	if err := copyFile(controlSrc, filepath.Join(shareExtDir, "vector.control")); err != nil {
		return fmt.Errorf("install vector.control: %w", err)
	}
	for _, sqlFile := range sqlFiles {
		if err := copyFile(sqlFile, filepath.Join(shareExtDir, filepath.Base(sqlFile))); err != nil {
			return fmt.Errorf("install %s: %w", filepath.Base(sqlFile), err)
		}
	}

	return nil
}

// copyFile copies src to dst via a temporary file in the same directory,
// then renames it into place, so a failed or interrupted copy never leaves
// dst half-written or clobbers a previously working file.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp, err := os.CreateTemp(filepath.Dir(dst), filepath.Base(dst)+".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := io.Copy(tmp, in); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", tmpPath, err)
	}

	return os.Rename(tmpPath, dst)
}
