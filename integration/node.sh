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
build_client whistle 53d5e614a83892360275163101011bc6aecbff74
build_client searchlight 5f03e4e8b6466fef6d4cf37380bf611e3a4209df
build_client flashlight 1d156d06481c87b2452f41e18672483532a0ae87
chmod -R a+rX "$out"
