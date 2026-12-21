#!/usr/bin/env bash
# Builds the throwaway repository every recording runs in: a small project with
# two releases already tagged and a few unreleased commits, one of which does not
# follow the conventional commit format. Dates are fixed so the changelog and
# history show the same release dates on every recording.
#
#   usage: vhs/demo-repo.sh <directory>
set -euo pipefail

dir="$1"
rm -rf "$dir"
mkdir -p "$dir"
cd "$dir"

git init -q
git symbolic-ref HEAD refs/heads/main
git config user.name "Rupert"
git config user.email "rupert@example.com"
git config commit.gpgsign false
git config tag.gpgsign false

commit() { # commit <date> <message> [body]
  echo "$2" >> notes.txt
  git add notes.txt
  if [ -n "${3:-}" ]; then
    GIT_AUTHOR_DATE="$1" GIT_COMMITTER_DATE="$1" git commit -q -m "$2" -m "$3"
  else
    GIT_AUTHOR_DATE="$1" GIT_COMMITTER_DATE="$1" git commit -q -m "$2"
  fi
}

tag() { # tag <date> <name>
  GIT_COMMITTER_DATE="$1" git tag -a "$2" -m "Release $2"
}

commit "2026-03-02T10:00:00Z" "feat: add the treat scheduler"
commit "2026-03-04T10:00:00Z" "fix(api): keep Gerald's walk times in order"
tag "2026-03-05T09:00:00Z" v1.0.0

commit "2026-05-11T10:00:00Z" "feat(api): let Arthur book a groomer"
commit "2026-05-12T10:00:00Z" "docs: explain treat limits"
commit "2026-05-14T10:00:00Z" "perf: cache the park map"
tag "2026-05-15T09:00:00Z" v1.1.0

commit "2026-07-20T10:00:00Z" "feat(walks): share a walk route with friends"
commit "2026-07-21T10:00:00Z" "fix: stop double-counting treats"
commit "2026-07-22T10:00:00Z" "tidy up the readme"
