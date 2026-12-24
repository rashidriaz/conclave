package lifecycle

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCompressDirRoundTrip(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatalf("write a.txt: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(src, "sub"), 0o755); err != nil {
		t.Fatalf("mkdir sub: %v", err)
	}
	if err := os.WriteFile(filepath.Join(src, "sub", "b.txt"), []byte("world"), 0o644); err != nil {
		t.Fatalf("write sub/b.txt: %v", err)
	}

	blob := filepath.Join(t.TempDir(), "archive.tar.gz")
	if err := compressDir(src, blob); err != nil {
		t.Fatalf("compressDir: %v", err)
	}
	if _, err := os.Stat(blob); err != nil {
		t.Fatalf("archive not written: %v", err)
	}

	dst := filepath.Join(t.TempDir(), "restored")
	if err := decompressDir(blob, dst); err != nil {
		t.Fatalf("decompressDir: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(dst, "a.txt"))
	if err != nil || string(got) != "hello" {
		t.Fatalf("a.txt = %q, %v; want hello, nil", got, err)
	}
	got, err = os.ReadFile(filepath.Join(dst, "sub", "b.txt"))
	if err != nil || string(got) != "world" {
		t.Fatalf("sub/b.txt = %q, %v; want world, nil", got, err)
	}
}

func TestSafeJoinRejectsPathEscape(t *testing.T) {
	if _, err := safeJoin(t.TempDir(), "../../etc/passwd"); err == nil {
		t.Fatal("expected an error for a path that escapes the destination")
	}
}

func TestSafeJoinAllowsNormalEntries(t *testing.T) {
	dir := t.TempDir()
	got, err := safeJoin(dir, "a/b.txt")
	if err != nil {
		t.Fatalf("safeJoin: %v", err)
	}
	want := filepath.Join(dir, "a", "b.txt")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
