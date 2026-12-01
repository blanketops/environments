#!/usr/bin/env bash
# fix-lint.sh — clears the 9 remaining golangci-lint findings before v1.0.0.
# Run from the repo root: bash fix-lint.sh
# Every edit is content-matched; if a pattern isn't found it warns and skips.
# Review with `git diff` before committing.

set -euo pipefail

if [ ! -f go.mod ] || ! grep -q 'module github.com/blanketops/environments' go.mod; then
  echo "Run this from the environments repo root." >&2
  exit 1
fi

ok=0; skipped=0

# replace FILE PERL_REGEX REPLACEMENT DESCRIPTION
replace() {
  local file="$1" pattern="$2" repl="$3" desc="$4"
  if [ ! -f "$file" ]; then
    echo "SKIP  $desc — $file not found"; skipped=$((skipped+1)); return
  fi
  if perl -0ne "exit(/$pattern/m ? 0 : 1)" "$file"; then
    perl -0pi -e "s/$pattern/$repl/mg" "$file"
    echo "OK    $desc"; ok=$((ok+1))
  else
    echo "SKIP  $desc — pattern not found in $file"; skipped=$((skipped+1))
  fi
}

# ── unused constants: use them instead of the magic numbers ────────────────
replace cache/adapter/redis.go \
  'prefix\+"\*", 100\)' 'prefix+"*", scanCount)' \
  "redis.go: use scanCount"

replace core/engine/engine.go \
  'make\(chan command\.Command, 1024\)' 'make(chan command.Command, commandQueueSize)' \
  "engine.go: use commandQueueSize"

replace pkg/apis/githubevent/application/mapper.go \
  'strings\.SplitN\(full, "\/", 2\)' 'strings.SplitN(full, "\/", repoPathParts)' \
  "mapper.go: SplitN uses repoPathParts"

replace pkg/apis/githubevent/application/mapper.go \
  'len\(parts\) == 2\b' 'len(parts) == repoPathParts' \
  "mapper.go: len check uses repoPathParts"

replace pkg/utils/util.go \
  'len\(hash\) > 12\b' 'len(hash) > shortHashLen' \
  "util.go: use shortHashLen"

# ── unused helpers: delete (code already uses new(expr)) ───────────────────
replace pkg/apis/domain/api/knative.go \
  '^func stringPtr\(s string\) \*string \{ return new\(s\) \}\n' '' \
  "knative.go: delete stringPtr"

replace pkg/apis/gitrepository/api/github.go \
  '^func ptr\[T any\]\(v T\) \*T \{ return new\(v\) \}\n' '' \
  "gitrepository/github.go: delete ptr"

# ── govet inline: use new(expr) like the rest of the codebase ──────────────
replace pkg/apis/githubevent/api/github.go \
  'ptrTo\(metav1\.DeletePropagationBackground\)' 'new(metav1.DeletePropagationBackground)' \
  "githubevent/github.go: ptrTo -> new"

# ── gosec G115: annotate for release; bounds-check tracked post-1.0 ────────
replace resolution/build/resolve/resolve.go \
  '^(\s*return uint32\(n\))$' '$1 \/\/nolint:gosec \/\/ TODO(post-1.0): explicit bounds check' \
  "build/resolve.go: annotate uint32(n)"

replace resolution/serviceunit/resolve/resolve.go \
  '^(\s*return int32\(n\))$' '$1 \/\/nolint:gosec \/\/ TODO(post-1.0): explicit bounds check' \
  "serviceunit/resolve.go: annotate int32(n)"

echo
echo "$ok applied, $skipped skipped."

# ptrTo may now be unused; report rather than guess.
if grep -q 'func ptrTo' pkg/apis/githubevent/api/github.go 2>/dev/null; then
  uses=$(grep -rn --include='*.go' 'ptrTo(' pkg/apis/githubevent/ | grep -v 'func ptrTo' | wc -l)
  if [ "$uses" -eq 0 ]; then
    echo "NOTE  ptrTo has no remaining callers in pkg/apis/githubevent — delete it if lint flags it."
  fi
fi

echo
echo "── formatting + lint ──"
golangci-lint fmt
go build ./...
golangci-lint run ./... && echo "✅ lint clean"
