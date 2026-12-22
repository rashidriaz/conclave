package provision

import (
	"bytes"
	"context"
	"os/exec"
	"runtime"
	"strings"
)

// PinnedWSLDistro is the WSL distro Codex is provisioned against on
// Windows. See decision 0014 for why this is a placeholder pending the
// user's actual pin, and how to change it.
const PinnedWSLDistro = "Ubuntu"

// CheckWSLDistro reports whether PinnedWSLDistro is installed. Always
// true on a non-Windows OS, where WSL doesn't apply - callers should
// gate this check on GOOS == "windows" && wanting Codex themselves if
// they need to know that, rather than reading non-Windows's true as
// "the distro exists".
func CheckWSLDistro(ctx context.Context) (found bool, err error) {
	if runtime.GOOS != "windows" {
		return true, nil
	}

	out, err := exec.CommandContext(ctx, "wsl", "-l", "-q").Output()
	if err != nil {
		return false, nil
	}

	// wsl -l -q prints distro names UTF-16LE on Windows, often with a
	// leading byte-order mark; decode defensively by stripping both
	// rather than assuming a specific encoding library is available.
	raw := bytes.TrimPrefix(out, []byte{0xff, 0xfe})
	cleaned := strings.ReplaceAll(string(raw), "\x00", "")
	for _, line := range strings.Split(cleaned, "\n") {
		if strings.TrimSpace(line) == PinnedWSLDistro {
			return true, nil
		}
	}
	return false, nil
}
