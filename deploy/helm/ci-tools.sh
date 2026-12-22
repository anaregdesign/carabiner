#!/usr/bin/env bash
# Linux amd64 tools for the GitHub Actions runner.
set -euo pipefail
cd "${RUNNER_TEMP:?}"
curl -fsSL --retry 3 -o helm.tar.gz https://get.helm.sh/helm-v4.2.3-linux-amd64.tar.gz
echo 'e9b88b4ee95b18c706839c28d3a0220e5bc470e9cd9262410c90793c45ff8b7c  helm.tar.gz' | sha256sum --check
tar -xzf helm.tar.gz linux-amd64/helm
echo "$PWD/linux-amd64" >> "$GITHUB_PATH"
if [[ ${1:-} == kind ]]; then
  curl -fsSL --retry 3 -o linux-amd64/kind \
    https://github.com/kubernetes-sigs/kind/releases/download/v0.33.0/kind-linux-amd64
  echo 'aee6151561422756b764a4ae28e7f44cda5af5a9eead3cc9985112b1de8d8e0d  linux-amd64/kind' | sha256sum --check
  chmod +x linux-amd64/kind
else
  python3 -m venv tools
  tools/bin/python3 -m pip install --only-binary=:all: PyYAML==6.0.3
  echo "$PWD/tools/bin" >> "$GITHUB_PATH"
fi
