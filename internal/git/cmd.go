package git

import (
	"bytes"
	"context"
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
// prints untranslated git messages, so output parsing does not depend on the user's locale.
func gitCmd(args ...string) *exec.Cmd { return gitCmdContext(context.Background(), args...) }

// gitCmdContext is gitCmd whose process is killed when ctx ends.
func gitCmdContext(ctx context.Context, args ...string) *exec.Cmd {
	// log.showSignature would print signature checks into log output and corrupt parsing.
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "log.showSignature=false"}, args...)...)
	cmd.Env = gitEnv(os.Environ())
	return cmd
}

// gitEnv drops the repository-selecting variables and the locale overrides LC_ALL, LANGUAGE and
// LC_MESSAGES, then sets LC_MESSAGES=C so git's own messages are untranslated. Child processes
// git starts (hooks, gpg, pinentry) inherit this environment too: they lose LC_ALL and LANGUAGE
// and see LC_MESSAGES=C; other LC_* variables are kept.
//
// GIT_CONFIG_COUNT and GIT_CONFIG_KEY_*/GIT_CONFIG_VALUE_* are deliberately NOT stripped: users
// and CI set them to configure git (credentials, safe.directory, identity) and anyone who can set
// them already controls the environment ship runs in, so removing them would break legitimate
// setups without adding protection.
func gitEnv(env []string) []string {
	out := make([]string, 0, len(env)+1)
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		switch name = strings.ToUpper(name); {
		case repoEnvVars[name], name == "LC_ALL", name == "LANGUAGE", name == "LC_MESSAGES":
		default:
			out = append(out, kv)
		}
	}
	return append(out, "LC_MESSAGES=C")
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
