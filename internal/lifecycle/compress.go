package lifecycle

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// compressDir tars+gzips srcDir into dstFile (stdlib archive/tar +
// compress/gzip - no new dependency for what's a well-trodden stdlib
// path). It writes to a temp file and renames into place, so a failed
// or interrupted compress never leaves a half-written archive.
func compressDir(srcDir, dstFile string) error {
	tmp, err := os.CreateTemp(filepath.Dir(dstFile), filepath.Base(dstFile)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp archive: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	gz := gzip.NewWriter(tmp)
	tw := tar.NewWriter(gz)

	walkErr := filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}

		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(rel)
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(tw, f)
		return err
	})

	closeErrs := [3]error{tw.Close(), gz.Close(), tmp.Close()}
	if walkErr != nil {
		return fmt.Errorf("compress %s: %w", srcDir, walkErr)
	}
	for _, e := range closeErrs {
		if e != nil {
			return fmt.Errorf("close archive writer: %w", e)
		}
	}

	return os.Rename(tmpPath, dstFile)
}

// decompressDir reverses compressDir, extracting srcFile into dstDir. It extracts into a sibling
// temp directory first and renames into place at the end, mirroring compressDir's own temp+rename
// pattern above - so a crash mid-extraction never leaves dstDir partially populated. recoverOne's
// "restoring" case depends on that: it treats dstDir's existence as "the restore finished",
// which is only true once this function makes it true atomically.
func decompressDir(srcFile, dstDir string) error {
	tmpDir, err := os.MkdirTemp(filepath.Dir(dstDir), filepath.Base(dstDir)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp restore dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	f, err := os.Open(srcFile)
	if err != nil {
		return fmt.Errorf("open archive %s: %w", srcFile, err)
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("open gzip reader for %s: %w", srcFile, err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read archive entry: %w", err)
		}

		target, err := safeJoin(tmpDir, hdr.Name)
		if err != nil {
			return err
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return fmt.Errorf("create dir %s: %w", target, err)
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return fmt.Errorf("create parent dir for %s: %w", target, err)
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode))
			if err != nil {
				return fmt.Errorf("create file %s: %w", target, err)
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return fmt.Errorf("write file %s: %w", target, err)
			}
			if err := out.Close(); err != nil {
				return fmt.Errorf("close file %s: %w", target, err)
			}
		}
	}

	return os.Rename(tmpDir, dstDir)
}

// safeJoin joins dstDir with a tar entry's name, rejecting an entry
// that would escape dstDir via ".." or an absolute path - a
// maliciously or corruptly crafted archive must not be able to write
// outside the restore destination ("zip slip").
func safeJoin(dstDir, name string) (string, error) {
	target := filepath.Join(dstDir, name)
	rel, err := filepath.Rel(dstDir, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("archive entry %q escapes destination %q", name, dstDir)
	}
	return target, nil
}
