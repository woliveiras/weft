#!/bin/sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
trap 'exit 1' HUP INT TERM

cd "$tmp"
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
zero=0000000000000000000000000000000000000000
printf 'refs/tags/v1 %s refs/tags/v1 %s\nrefs/heads/other %s refs/heads/other %s\n(delete) %s refs/heads/main %s\n' \
  "$zero" "$zero" "$zero" "$zero" "$zero" "$zero" |
  "$root/.githooks/pre-push" origin fixture

git init -q --template= --initial-branch=main fixture
cd fixture
git config user.name 'Weft fixture'
git config user.email 'weft-fixture@example.invalid'
export XDG_CONFIG_HOME="$tmp/config" XDG_STATE_HOME="$tmp/state"
cat > Makefile <<'EOF'
check:
	test "$$(cat result)" = pass
	test ! -e untracked
	test -z "$$GIT_DIR"
EOF
printf 'base\n' > result
git add Makefile result
git commit -qm 'Base commit'
base=$(git rev-parse HEAD)
printf 'pass\n' > result
git add result
git commit -qm 'Passing commit'
passing=$(git rev-parse HEAD)
printf 'fail\n' > result
git add result
git commit -qm 'Failing commit'
failing=$(git rev-parse HEAD)
printf 'dirty\n' > result
touch untracked

run_hook() {
  printf 'refs/heads/main %s refs/heads/main %s\n' "$1" "${2:-$base}" > "$tmp/refs"
  GIT_DIR="$PWD/.git" git -c core.hooksPath="$root/.githooks" hook run --to-stdin="$tmp/refs" pre-push -- origin fixture
}

review() {
  "$root/.githooks/review" report "$@"
}

expect_denied() {
  reason=$1
  shift
  if run_hook "$@" > "$tmp/failure" 2>&1; then
    echo "The hook accepted an update expected to fail: $reason" >&2
    exit 1
  fi
  grep -F "$reason" "$tmp/failure"
}

review "$base" "$passing" > "$tmp/report"
grep -Fx "Candidate: $passing" "$tmp/report"
grep -Fx 'Manual approval: not required' "$tmp/report"
run_hook "$passing"
expect_denied "pre-push: make check failed for $failing" "$failing"
expect_denied 'approval missing' "$passing" "$zero"
test "$(git rev-parse HEAD)" = "$failing"
test "$(cat result)" = dirty
test -e untracked

printf 'pass\n' > result
printf 'Review instructions\n' > AGENTS.md
git add result AGENTS.md
git commit -qm 'Sensitive change'
sensitive=$(git rev-parse HEAD)
git rm -q AGENTS.md
git commit -qm 'Remove sensitive change from final tree'
reverted=$(git rev-parse HEAD)

mkdir subdirectory
(cd subdirectory && review "$passing" "$reverted") > "$tmp/report"
grep -Fx 'Manual approval: required' "$tmp/report"
grep -F "$sensitive" "$tmp/report"
expect_denied 'approval missing' "$sensitive" "$passing"
expect_denied 'approval missing' "$reverted" "$passing"

mkdir -p "$XDG_CONFIG_HOME/weft" "$XDG_STATE_HOME/weft/reviews"
ssh-keygen -q -t ed25519 -N '' -f "$tmp/maintainer"
ssh-keygen -q -t ed25519 -N '' -f "$tmp/untrusted"
printf 'weft-maintainer %s\n' "$(cat "$tmp/maintainer.pub")" > "$XDG_CONFIG_HOME/weft/review_allowed_signers"

sign_fixture() {
  printf 'refs/heads/main\nbase %s\ncandidate %s\n' "$1" "$2" |
    ssh-keygen -q -Y sign -n weft-main-review-v1 -f "$tmp/$3" > "$4"
}

state="$XDG_STATE_HOME/weft/reviews"
sign_fixture "$passing" "$sensitive" untrusted "$state/$passing.$sensitive.sig"
expect_denied 'approval invalid' "$sensitive" "$passing"

approve() (
  export WEFT_REVIEW_SIGNING_KEY="$tmp/maintainer"
  export WEFT_TEST_REVIEW="$root/.githooks/review" WEFT_TEST_BASE="$2" WEFT_TEST_CANDIDATE="$3"
  # The child shell expands these variables inside its pseudo-terminal.
  # shellcheck disable=SC2016
  command='exec "$WEFT_TEST_REVIEW" approve "$WEFT_TEST_BASE" "$WEFT_TEST_CANDIDATE"'
  : > "$tmp/approval-output"
  send_response() {
    attempts=0
    until grep -Fq 'Approve the displayed commits? [y/N]' "$tmp/approval-output"; do
      [ "$attempts" -lt 100 ] || return 1
      attempts=$((attempts + 1))
      sleep 0.05
    done
    printf '%b' "$1"
  }
  send_response "$1" | {
    case "$(uname -s)" in
      Linux) script -q -e -c "$command" /dev/null ;;
      *) script -q /dev/null sh -c "$command" ;;
    esac
  } > "$tmp/approval-output" 2>&1
)

expect_unapproved() {
  reason=$1
  if approve "$2" "$passing" "$reverted"; then
    echo "An interactive review was accepted despite $reason" >&2
    exit 1
  fi
  grep -F "review: $reason" "$tmp/approval-output"
  test ! -e "$state/$passing.$reverted.sig"
}

for response in '\n' 'n\n' 'unexpected\n'; do
  expect_unapproved 'approval declined' "$response"
done
expect_unapproved 'approval requires an interactive maintainer' '\004'

# Sign through the interactive command and verify the result through pre-push.
approve 'y\n' "$passing" "$sensitive"
grep -F "Base: $passing" "$tmp/approval-output"
grep -F "Candidate: $sensitive" "$tmp/approval-output"
grep -F "Approval recorded for $passing to $sensitive" "$tmp/approval-output"
run_hook "$sensitive" "$passing"
cp "$state/$passing.$sensitive.sig" "$state/$passing.$reverted.sig"
expect_denied 'approval invalid' "$reverted" "$passing"
cp "$state/$passing.$sensitive.sig" "$state/$base.$sensitive.sig"
expect_denied 'approval invalid' "$sensitive" "$base"
approve 'Y\n' "$passing" "$reverted"
run_hook "$reverted" "$passing"

printf 'fail\n' > result
printf 'Review instructions\n' > AGENTS.md
git add result AGENTS.md
git commit -qm 'Approved candidate still has to pass automated checks'
approved_failure=$(git rev-parse HEAD)
sign_fixture "$reverted" "$approved_failure" maintainer "$state/$reverted.$approved_failure.sig"
expect_denied "pre-push: make check failed for $approved_failure" "$approved_failure" "$reverted"

printf 'trailing space \n' > result
git add result
git commit -qm 'Whitespace regression'
expect_denied 'diff whitespace check failed' "$(git rev-parse HEAD)" "$approved_failure"
test -z "$(find .git -maxdepth 1 -name 'weft-pre-push.*' -print -quit)"
