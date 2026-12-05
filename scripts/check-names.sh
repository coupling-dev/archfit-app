#!/bin/sh
# Reject old project homes, not personal logins.
# This script contains the rule itself.
# Listed vendored paths come from the pinned engine/Action. Tests that prove the
# old Action home is refused name it. Workflow parser tests retain the v4 Action contract.
set -eu
pattern='alexei-led/(archfit|homebrew-tap|tap/archfit)|ghcr\.io/alexei-led|archfit(-app)?/v[0-9]+\b'
if git grep -n -I -E "$pattern" -- \
  ':!internal/wire/workflow/workflow_test.go' \
  ':!internal/gate/upload_result_test.go' \
  ':!internal/control/onboarding/setup_test.go' \
  ':!internal/wire/testdata/envelope-v2/invalid-bare-policy-digest.expect.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-bare-policy-digest.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-baseline-digest.expect.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-baseline-digest.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-event.expect.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-event.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-kind.expect.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-kind.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-missing-target-sha.expect.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-missing-target-sha.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-payload-digest.expect.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-payload-digest.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-push-with-pull-request.expect.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-push-with-pull-request.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-schema-version.expect.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-schema-version.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-target-ref.expect.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-target-ref.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-unknown-key.expect.json' \
  ':!internal/wire/testdata/envelope-v2/invalid-unknown-key.json' \
  ':!internal/wire/testdata/envelope-v2/merge-group.expect.json' \
  ':!internal/wire/testdata/envelope-v2/merge-group.json' \
  ':!internal/wire/testdata/envelope-v2/pull-request.expect.json' \
  ':!internal/wire/testdata/envelope-v2/pull-request.json' \
  ':!internal/wire/testdata/envelope-v2/push.expect.json' \
  ':!internal/wire/testdata/envelope-v2/push.json' \
  ':!internal/wire/testdata/envelope-v2/rerun.expect.json' \
  ':!internal/wire/testdata/envelope-v2/rerun.json' \
  ':!internal/wire/testdata/envelope-v2/stand-in.payload' \
  ':!scripts/check-names.sh'; then
  echo 'check-names: replace the old home with github.com/coupling-dev/archfit, archfit-app, archfit-action, or ghcr.io/coupling-dev/archfit' >&2
  exit 1
fi
