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
build_client whistle 86314d3f228d86ff9aba48354356a29796cfd9bb
build_client searchlight 49ddc5b333caf82f368d6046fc2b69d27ee02695
build_client flashlight 6653ac83d97851df59955968832e632dbbd83676
chmod -R a+rX "$out"
