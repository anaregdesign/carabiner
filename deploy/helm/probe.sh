#!/usr/bin/env bash
# Check an API Pod, a Store Pod or an API Service through a short-lived local port-forward.
set -euo pipefail
if [[ $# -ne 8 ]]; then
  echo "usage: $0 CONTEXT NAMESPACE RELEASE PKI_DIR SMOKE_BINARY POD_OR_SERVICE write|read|deny|health RUN_ID" >&2
  exit 2
fi
context=$1 ns=$2 release=$3 dir=$4 smoke=$5 target=$6 mode=$7 id=$8
identity=app
remote=8443
case "$mode" in
  deny) identity=operator ;;
  health) remote=8081 ;;
  read|write) ;;
  *) exit 2 ;;
esac
log=$(mktemp)
kubectl --context "$context" -n "$ns" port-forward --address=127.0.0.1 "$target" ":$remote" >"$log" 2>&1 &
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
if [[ $mode == health ]]; then
  for path in livez readyz; do
    for method in GET HEAD; do
      args=(-qsS)
      if [[ $method == HEAD ]]; then args+=(--head); fi
      status=$(curl "${args[@]}" --noproxy '*' --max-time 4 -o /dev/null -w '%{http_code}' \
        "http://127.0.0.1:$port/$path")
      [[ $status == 204 ]] || { echo "$method /$path returned $status" >&2; exit 1; }
    done
  done
  for path in metrics flashlight/metrics flashlight.v1.DocumentService/Get; do
    status=$(curl -qsS --noproxy '*' --max-time 4 -o /dev/null -w '%{http_code}' \
      "http://127.0.0.1:$port/$path")
    [[ $status == 404 ]] || { echo "Unexpected /$path status $status" >&2; exit 1; }
  done
  exit 0
fi
"$smoke" -addr "127.0.0.1:$port" -server "$release.$ns.svc.cluster.local" -tls "$dir/$identity" -mode "$mode" -id "$id" \
  -searchlight="$([[ ${CARABINER_SMOKE_MODE:-polling} == disabled ]] && echo false || echo true)"
