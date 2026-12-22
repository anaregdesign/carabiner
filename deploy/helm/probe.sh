#!/usr/bin/env bash
# Check a single API Pod or Service through a short-lived local port-forward.
set -euo pipefail
if [[ $# -ne 8 ]]; then
  echo "usage: $0 CONTEXT NAMESPACE RELEASE PKI_DIR SMOKE_BINARY POD_OR_SERVICE write|read|deny RUN_ID" >&2
  exit 2
fi
context=$1 ns=$2 release=$3 dir=$4 smoke=$5 target=$6 mode=$7 id=$8
identity=app
if [[ $mode == deny ]]; then identity=probe; fi
log=$(mktemp)
kubectl --context "$context" -n "$ns" port-forward --address=127.0.0.1 "$target" :8443 >"$log" 2>&1 &
pid=$!
cleanup() {
  kill "$pid" 2>/dev/null || true
  wait "$pid" 2>/dev/null || true
  unlink "$log"
}
trap cleanup EXIT
for i in {1..100}; do
  port=$(sed -n 's/^Forwarding from 127\.0\.0\.1:\([0-9]*\) .*/\1/p' "$log" | head -1)
  if [[ -n $port ]]; then break; fi
  kill -0 "$pid" 2>/dev/null || break
  sleep 0.1
done
if [[ -z $port ]]; then cat "$log" >&2; exit 1; fi
echo "$target ($mode)"
"$smoke" -addr "127.0.0.1:$port" -server "$release.$ns.svc.cluster.local" -tls "$dir/$identity" -mode "$mode" -id "$id"
