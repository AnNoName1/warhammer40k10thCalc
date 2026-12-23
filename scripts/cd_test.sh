#!/usr/bin/env bash
# Copyright (c) 2026 Olbutov Aleksandr
#
# Permission is hereby granted, free of charge, to any person obtaining a copy
# of this software and associated documentation files (the "Software"), to deal
# in the Software without restriction, including without limitation the rights
# to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
# copies of the Software, and to permit persons to whom the Software is
# furnished to do so, subject to the following conditions:
#
# The above copyright notice and this permission notice shall be included in
# all copies or substantial portions of the Software.
#
# THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
# IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
# FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
# AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
# LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
# OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
# SOFTWARE.

set -euo pipefail

workflow=.github/workflows/cd.yml
export GITHUB_SHA=0123456789012345678901234567890123456789
expected="ghcr.io/example/calculator:$GITHUB_SHA"

trigger() {
  local branches
  branches=$(yq -er '.on.push.branches[]' "$workflow")
  [[ "$branches" == master ]] || { echo "Expected master trigger, got $branches"; exit 1; }
}

image() {
  local prepare actual
  prepare=$(yq -er '.jobs.build-and-push.steps[] | select(.id == "image").run' "$workflow")
  export GITHUB_OUTPUT="$work/output" GITHUB_REPOSITORY=Example/Calculator
  bash -eu -c "$prepare"
  actual=$(awk -F= '$1 == "reference" {print $2}' "$GITHUB_OUTPUT")
  [[ "$actual" == "$expected" ]] || { echo "Expected $expected, got $actual"; exit 1; }
}

values() {
  local target update before
  target=$(yq -er '.jobs.update-gitops.env.VALUES' "$workflow")
  [[ "$target" == cluster-config/apps/web-server/values-prod.yaml ]] || { echo "Expected production Helm values, got $target"; exit 1; }
  update=$(yq -er '.jobs.update-gitops.steps[] | select(.id == "update").run' "$workflow")
  export IMAGE="$expected" VALUES="$work/values.yaml"
  printf 'rollout:\n  enabled: true\nsidecar:\n  image: proxy:v1\n' > "$VALUES"
  bash -eu -c "$update"
  yq -e '((.image.repository + ":" + .image.tag) == strenv(IMAGE)) and
         ((.image.tag | tag) == "!!str") and .rollout.enabled and .sidecar.image == "proxy:v1"' "$VALUES" >/dev/null ||
    { echo "Expected $IMAGE with rollout and sidecar preserved, got:"; cat "$VALUES"; exit 1; }
  before=$(cat "$VALUES")
  bash -eu -c "$update"
  diff -u <(echo "$before") "$VALUES"
}

work=$(mktemp -d)
trap 'rm -f "$work/output" "$work/values.yaml"; rmdir "$work"' EXIT
case ${1:-all} in
  all) trigger; image; values ;;
  trigger|image|values) "$1" ;;
  *) echo "Unknown CD test: $1"; exit 2 ;;
esac
