package provision

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
)

// Selection is which CLI(s) the user picked at install time (Issue #9:
// "User picks Claude-only/Codex-only/both at install").
type Selection struct {
	Claude bool
	Codex  bool
}

// Status is one CLI's provisioning outcome.
type Status struct {
	CLI       string
	Version   string
	Installed bool
	Err       error
}

// PostgresStatus is the native-Postgres check's outcome (decision 0015).
// Unlike the CLI Statuses, Conclave never installs Postgres itself, so
// this only ever reports what it found.
type PostgresStatus struct {
	Version   string
	Found     bool
	VersionOK bool
}

// Report is the outcome of one Provision call.
type Report struct {
	Statuses      []Status
	Postgres      PostgresStatus
	WSLDistroOK   bool
	WSLDistroErr  error
	WSLDistroSeen bool
}

// Provision detects each CLI the Selection wants, installs it if
// missing, checks for a native Postgres install (always - decision 0015
// made it a required dependency, not optional per Selection), and - if
// Codex is wanted and this is Windows - checks for the pinned WSL distro
// Codex needs there. It never installs the WSL distro itself: that needs
// the Windows optional-feature flow (and possibly a reboot), which no
// installer step should trigger silently. It never installs Postgres
// itself either, for the same reason DetectPostgres documents.
func Provision(ctx context.Context, sel Selection) Report {
	var report Report

	if sel.Claude {
		report.Statuses = append(report.Statuses, provisionOne(ctx, CLIClaude))
	}
	if sel.Codex {
		report.Statuses = append(report.Statuses, provisionOne(ctx, CLICodex))

		if runtime.GOOS == "windows" {
			report.WSLDistroSeen = true
			report.WSLDistroOK, report.WSLDistroErr = CheckWSLDistro(ctx)
		}
	}

	version, found, versionOK := DetectPostgres(ctx)
	report.Postgres = PostgresStatus{Version: version, Found: found, VersionOK: versionOK}

	return report
}

func provisionOne(ctx context.Context, cli string) Status {
	if version, found := DetectCLI(ctx, cli); found {
		return Status{CLI: cli, Version: version, Installed: true}
	}

	if err := InstallCLI(ctx, cli); err != nil {
		return Status{CLI: cli, Err: err}
	}

	version, found := DetectCLI(ctx, cli)
	if !found {
		return Status{CLI: cli, Err: fmt.Errorf("installed %s but it still isn't runnable on PATH", cli)}
	}
	return Status{CLI: cli, Version: version, Installed: true}
}

// npmPackages maps each CLI to the npm package decision 0014 pins for
// it. Cross-platform: npm itself is cross-platform, so this is the one
// install path every OS shares, rather than three separate package
// managers.
var npmPackages = map[string]string{
	CLIClaude: "@anthropic-ai/claude-code",
	CLICodex:  "@openai/codex",
}

// InstallCLI installs cli via its pinned npm package. Returns an error
// naming the missing prerequisite if npm itself isn't on PATH, rather
// than a confusing exec failure.
func InstallCLI(ctx context.Context, cli string) error {
	pkg, ok := npmPackages[cli]
	if !ok {
		return fmt.Errorf("no install recipe for %q", cli)
	}
	if _, err := exec.LookPath("npm"); err != nil {
		return fmt.Errorf("npm is required to install %s but isn't on PATH: %w", cli, err)
	}

	cmd := exec.CommandContext(ctx, "npm", "install", "-g", pkg)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("npm install -g %s: %w\n%s", pkg, err, out)
	}
	return nil
}
