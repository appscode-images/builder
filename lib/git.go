package lib

import (
	"bytes"
	"strings"

	shell "gomodules.xyz/go-sh"
)

func RemoteBranchExists(sh *shell.Session, branch string) bool {
	data, err := sh.Command("git", "ls-remote", "--heads", "origin", branch).Output()
	if err != nil {
		panic(err)
	}
	return len(bytes.TrimSpace(data)) > 0
}

func LastCommitSHA(sh *shell.Session) string {
	// git show -s --format=%H
	data, err := sh.Command("git", "show", "-s", "--format=%H").Output()
	if err != nil {
		panic(err)
	}
	commits := strings.Fields(string(data))
	return commits[0]
}

// KeepForkWorkflows makes .github/workflows on the current branch identical to the
// fork's default branch (origin/HEAD) and commits the result if anything changed.
//
// Build branches start from an upstream commit, which usually carries a newer
// .github/workflows than the fork has. GitHub refuses a push that creates or
// updates workflow files unless the token has the workflows permission, which the
// builder's App token does not have. Build branches never run upstream's CI, so the
// fork's own workflow files are kept and only the upstream Dockerfiles plus the
// cherry-picks are pushed.
func KeepForkWorkflows(sh *shell.Session) error {
	const dir = ".github/workflows"
	if err := sh.Command("git", "rm", "-r", "-q", "--ignore-unmatch", "--", dir).Run(); err != nil {
		return err
	}
	// The fork's default branch may have no workflows at all; then the directory stays removed.
	if err := sh.Command("git", "cat-file", "-e", "origin/HEAD:"+dir).Run(); err == nil {
		if err := sh.Command("git", "checkout", "origin/HEAD", "--", dir).Run(); err != nil {
			return err
		}
	}
	// git diff --cached --quiet exits 1 when something is staged.
	if err := sh.Command("git", "diff", "--cached", "--quiet").Run(); err == nil {
		return nil
	}
	return sh.Command("git", "commit", "-s", "-m", "Keep fork's "+dir+" (build branch)").Run()
}
