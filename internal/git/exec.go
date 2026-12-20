package git

// Run runs git with args in an environment where repository-selecting variables
// (GIT_DIR, GIT_WORK_TREE, ...) are stripped, so `-C <path>` is authoritative, and returns
// stdout. On failure the error carries git's trimmed stderr.
//
// GIT_CONFIG_COUNT/GIT_CONFIG_KEY_n/GIT_CONFIG_VALUE_n are deliberately not stripped:
// users rely on them to inject config and they cannot redirect ship to another repository.
func Run(args ...string) ([]byte, error) {
	return runGit(gitCmd(args...))
}

// SigningFormatArgs returns the `-c gpg.format=ssh` option ship passes to git when key is
// an SSH key, and nil otherwise, so printed recovery commands match what ship runs.
func SigningFormatArgs(key string) []string {
	if isSSHSigningKey(key) {
		return []string{"-c", "gpg.format=ssh"}
	}
	return nil
}
