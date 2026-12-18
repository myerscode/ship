package git

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// repoEnvVars select a repository or its storage. They are stripped so that `-C <path>`
// is authoritative even when ship runs inside a git hook or with GIT_DIR exported.
var repoEnvVars = map[string]bool{
	"GIT_DIR":                          true,
	"GIT_WORK_TREE":                    true,
	"GIT_COMMON_DIR":                   true,
	"GIT_INDEX_FILE":                   true,
	"GIT_OBJECT_DIRECTORY":             true,
	"GIT_ALTERNATE_OBJECT_DIRECTORIES": true,
	"GIT_NAMESPACE":                    true,
	"GIT_PREFIX":                       true,
}

// gitCmd builds a git command that ignores repository-selecting environment variables and
// prints untranslated messages, so output parsing does not depend on the user's locale.
func gitCmd(args ...string) *exec.Cmd {
	// log.showSignature would print signature checks into log output and corrupt parsing.
	cmd := exec.Command("git", append([]string{"-c", "log.showSignature=false"}, args...)...)
	env := os.Environ()
	cmd.Env = make([]string, 0, len(env)+1)
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if !repoEnvVars[strings.ToUpper(name)] {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "LC_ALL=C")
	return cmd
}

// runGit runs cmd and returns its stdout. On failure the error carries git's trimmed stderr,
// so callers report "fatal: not a git repository" instead of a bare "exit status 128".
func runGit(cmd *exec.Cmd) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return stdout.Bytes(), fmt.Errorf("%w: %s", err, msg)
		}
		return stdout.Bytes(), err
	}
	return stdout.Bytes(), nil
}
