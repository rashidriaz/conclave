package provision

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// writeFakeCLI creates a tiny script on PATH (scoped to this test, via
// t.Setenv) that responds to --version, so DetectCLI/Provision can be
// tested without depending on the real claude/codex CLIs being
// installed wherever tests run.
func writeFakeCLI(t *testing.T, dir, name, version string) {
	t.Helper()
	var path, script string
	if runtime.GOOS == "windows" {
		path = filepath.Join(dir, name+".cmd")
		script = "@echo " + version + "\r\n"
	} else {
		path = filepath.Join(dir, name)
		script = "#!/bin/sh\necho " + version + "\n"
	}
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake CLI %s: %v", name, err)
	}
}

func TestDetectCLIFindsAFakeBinaryOnPATH(t *testing.T) {
	dir := t.TempDir()
	writeFakeCLI(t, dir, "claude", "1.2.3")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	version, found := DetectCLI(context.Background(), "claude")
	if !found {
		t.Fatal("expected to find the fake claude CLI on PATH")
	}
	if version != "1.2.3" {
		t.Fatalf("version = %q, want 1.2.3", version)
	}
}

func TestDetectCLIReportsNotFoundWhenAbsent(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, found := DetectCLI(context.Background(), "claude"); found {
		t.Fatal("expected not to find claude when PATH has no such binary")
	}
}

func TestInstallCLIRejectsUnknownCLI(t *testing.T) {
	if err := InstallCLI(context.Background(), "some-other-cli"); err == nil {
		t.Fatal("expected an error for a CLI with no install recipe")
	}
}

func TestInstallCLIErrorsWithoutNpmOnPATH(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if err := InstallCLI(context.Background(), CLIClaude); err == nil {
		t.Fatal("expected an error when npm is not on PATH")
	}
}

func TestProvisionDetectsAlreadyInstalledCLIsWithoutInstalling(t *testing.T) {
	dir := t.TempDir()
	writeFakeCLI(t, dir, "claude", "1.0.0")
	writeFakeCLI(t, dir, "codex", "2.0.0")
	// No npm on PATH at all - if Provision tried to install, it would
	// fail; since both CLIs are already "installed", it must not try.
	t.Setenv("PATH", dir)

	report := Provision(context.Background(), Selection{Claude: true, Codex: true})
	if len(report.Statuses) != 2 {
		t.Fatalf("got %d statuses, want 2", len(report.Statuses))
	}
	for _, s := range report.Statuses {
		if !s.Installed || s.Err != nil {
			t.Fatalf("status %+v, want Installed=true, Err=nil", s)
		}
	}
}

func TestProvisionOnlyChecksRequestedCLIs(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	report := Provision(context.Background(), Selection{Claude: false, Codex: false})
	if len(report.Statuses) != 0 {
		t.Fatalf("got %d statuses for an empty selection, want 0", len(report.Statuses))
	}
}

func TestDetectPostgresFindsAFakePsqlOnPATH(t *testing.T) {
	dir := t.TempDir()
	writeFakeCLI(t, dir, "psql", "psql (PostgreSQL) 17.2")
	t.Setenv("PATH", dir)

	version, found, versionOK := DetectPostgres(context.Background())
	if !found {
		t.Fatal("expected to find the fake psql on PATH")
	}
	if !versionOK {
		t.Fatalf("version %q should satisfy the pinned major version", version)
	}
}

func TestDetectPostgresReportsNotFoundWhenAbsent(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, found, _ := DetectPostgres(context.Background()); found {
		t.Fatal("expected not to find psql when PATH has no such binary")
	}
}

func TestCheckWSLDistroIsAlwaysTrueOffWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("this assertion is about non-Windows behavior")
	}
	found, err := CheckWSLDistro(context.Background())
	if err != nil || !found {
		t.Fatalf("CheckWSLDistro off Windows = %v, %v; want true, nil", found, err)
	}
}

func TestFakeCLIScriptIsActuallyExecutable(t *testing.T) {
	dir := t.TempDir()
	writeFakeCLI(t, dir, "probe", "ok")
	name := "probe"
	if runtime.GOOS == "windows" {
		name += ".cmd"
	}
	out, err := exec.Command(filepath.Join(dir, name)).Output()
	if err != nil {
		t.Fatalf("run fake CLI directly: %v", err)
	}
	if got := string(out); got != "ok\n" && got != "ok\r\n" {
		t.Fatalf("fake CLI output = %q, want ok", got)
	}
}
