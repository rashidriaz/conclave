package git

import (
	"context"
	"fmt"
)

// OpenPR opens a pull request for branch against baseBranch in the GitHub
// repository at repoPath's origin remote, via the gh CLI (decision 0012).
// It returns the created PR's URL, which gh prints on success.
func OpenPR(ctx context.Context, repoPath, branch, baseBranch, title, body string) (string, error) {
	url, err := run(ctx, repoPath, "gh", "pr", "create",
		"--head", branch,
		"--base", baseBranch,
		"--title", title,
		"--body", body,
	)
	if err != nil {
		return "", fmt.Errorf("open PR for %s: %w", branch, err)
	}
	return url, nil
}
