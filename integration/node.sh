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
build_client whistle 168f16703ac759bf9cae01e86f7db00f64bbd527
build_client searchlight 75ba59e9380204456075563a412ed6e2f6176a80
build_client flashlight 8ab3c266cdcac76fc583ab3a6d92ee0802873763
chmod -R a+rX "$out"
