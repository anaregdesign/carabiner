#!/usr/bin/env bash
# Build the upstream clients without a package publication dependency.
set -euo pipefail
out=$1
mkdir -p "$out"
build_client() {
  local name=$1 commit=$2 dest="$out/$1"
  mkdir "$dest"
  if [[ -n ${SDK_CHECKOUTS:-} ]]; then
    git -C "$SDK_CHECKOUTS/$name" archive "$commit" sdks/node | tar -xf - -C "$dest" --strip-components=2
  else
    curl -fsSL --retry 3 "https://codeload.github.com/anaregdesign/$name/tar.gz/$commit" |
      tar -xz -C "$dest" --strip-components=3 "$name-$commit/sdks/node"
  fi
  (cd "$dest" && npm ci --ignore-scripts --no-audit --no-fund && npm run build)
}
build_client whistle 2cdc258619b03ef53fa0d8fda100300f2a6d7bbc
build_client searchlight 49ddc5b333caf82f368d6046fc2b69d27ee02695
build_client flashlight 12e0964987cfbe239dbb0bec464b27ee9a222cff
chmod -R a+rX "$out"
