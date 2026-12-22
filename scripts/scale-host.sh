#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
name=carabiner-scale-$(openssl rand -hex 6)
work=$(mktemp -d "${TMPDIR:-/tmp}/carabiner-scale.XXXXXX")
cleanup(){
  local rc=$?
  set +e
  docker rm -fv "$name-test" >/dev/null 2>&1
  for i in {1..9}; do docker rm -fv "$name-store-$i" >/dev/null 2>&1 & done
  wait
  docker network rm "$name" >/dev/null 2>&1
  rm -rf -- "$work"
  exit "$rc"
}
trap cleanup EXIT
trap 'exit 130' INT TERM
export CGO_ENABLED=0 GOOS=linux
GOARCH=$(docker version --format '{{.Server.Arch}}')
export GOARCH
mkdir -m755 "$work/tools" "$work/test"
mkdir "$work/sync"
chmod 777 "$work/sync"
if [[ ${CARABINER_MEASURE:-0} == 1 ]]; then
    go test -tags scale -c -o "$work/tools/qualify" ./internal/host
elif [[ -n ${CARABINER_BINARY:-} ]]; then
    cp "$CARABINER_BINARY" "$work/tools/carabiner"
else
    go build -o "$work/tools/carabiner" ./cmd/carabiner
fi
go test -tags scale -c -o "$work/tools/check" ./integration/scale
chmod 755 "$work/tools/"*
ca() {
    openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days 1 -subj "/CN=check-$1" -config /dev/null -addext basicConstraints=critical,CA:TRUE -addext keyUsage=critical,keyCertSign -keyout "$work/issuer.key" -out "$work/issuer.pem" 2>"$work/ca.log"
}
leaf() {
    local out=$work/$1
    mkdir -m755 "$out"
    cp "$work/issuer.pem" "$out/ca.pem"
    openssl req -new -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -config /dev/null -subj "/CN=${1##*/}" -keyout "$out/key.pem" -out "$work/req.csr" 2>"$work/request.log"
    openssl x509 -req -in "$work/req.csr" -CA "$out/ca.pem" -CAkey "$work/issuer.key" -set_serial "0x$(openssl rand -hex 16)" -days 1 -out "$out/cert.pem" -extfile /dev/stdin 2>"$work/leaf.log" <<CERT
basicConstraints=critical,CA:FALSE
keyUsage=critical,digitalSignature
extendedKeyUsage=$2
subjectAltName=$3
CERT
    chmod 644 "$out"/*.pem
}
ca stores
for n in {1..9}; do leaf "store-$n" serverAuth,clientAuth "DNS:store-$n,URI:hitch://store/$n"; done
leaf test/operator clientAuth URI:hitch://operator/ops
leaf test/coordinator clientAuth URI:hitch://coordinator/client
ca endpoint
leaf test/server serverAuth IP:127.0.0.1,DNS:localhost
ca probe
leaf test/probe clientAuth URI:spiffe://test/probe
ca whistle
leaf test/whistle clientAuth URI:spiffe://whistle.test/app
leaf test/pull clientAuth URI:spiffe://whistle.test/pull
docker network create ${CARABINER_TEST_SUBNET:+--subnet "$CARABINER_TEST_SUBNET"} "$name" >/dev/null
store=ghcr.io/anaregdesign/hitch-store@sha256:0d3f2a8920b3e4d1c63bfec1a3bd72142f0368c76413bdcb5024010b125d0328
seeds=1=https://store-1:8443,2=https://store-2:8443,3=https://store-3:8443
incarnation=$(openssl rand -hex 16)
positions=(whistle.t{0..8}/jobs/0)
entries=(t{0..8}/1)
if [[ ${CARABINER_MEASURE:-0} == 1 ]]; then
    positions=(whistle.scale/jobs/{0,1024,2048,3072} whistle.scale/retry-pull/{0,820,1640,2460,3280})
    entries=(expiry/1 extra/1 medium/128 scale/4096)
fi
grants=
topics='['
for item in "${entries[@]}"; do
  keyspace=whistle.${item%/*}
  grants="${grants:+$grants,}coordinator/client=$keyspace,operator/ops=$keyspace"
  for topic in jobs retry-pull; do
    if [[ $topics != '[' ]]; then topics+=','; fi
    topics+='{"keyspace":"'"$keyspace"'","id":"'"$topic"'","partitions":'"${item#*/}"',"publishers":["client"],"groups":{"pull":["client"]},"retention_bytes":2097152,"retain_until_ack":true}'
  done
done
topics+=']'
printf '%s\n' "$topics" > "$work/test/policy.json"
chmod 644 "$work/test/policy.json"
splits=$(python3 integration/scale/leaders.py splits "${positions[@]}")
for id in {1..9}; do
  if [[ $id = 4 ]]; then python3 integration/scale/leaders.py ready --tls "$work/test/operator" --name "$name" "${positions[@]}"; fi
  args=()
  if ((id<=3)); then
    args+=(--env HITCH_STORE_BOOTSTRAP=true --env HITCH_CLUSTER_INCARNATION="$incarnation" --env HITCH_STORE_SPLITS="$splits" -p 127.0.0.1::8443)
  fi
  docker run --network "$name" --detach --network-alias "store-$id" --name "$name-store-$id" \
    --mount type=volume,target=/var/lib/hitch --mount "type=bind,source=$work/store-$id,target=/tls,readonly" \
    --env HITCH_STORE_ID="$id" --env HITCH_STORE_DATA_DIR=/var/lib/hitch \
    --env HITCH_STORE_KEYSPACE_GRANTS="$grants" \
    --env HITCH_STORE_MESSAGING="$topics" \
    --env HITCH_STORE_SEEDS="$seeds" "${args[@]}" \
    --env HITCH_TLS_CA_FILE=/tls/ca.pem --env HITCH_TLS_CERT_FILE=/tls/cert.pem \
    --env HITCH_TLS_KEY_FILE=/tls/key.pem "$store" >/dev/null
done
python3 integration/scale/leaders.py spread --tls "$work/test/operator" --name "$name" "${positions[@]}"
python3 integration/scale/leaders.py check --tls "$work/test/operator" --name "$name" "${positions[@]}"

if [[ ${CARABINER_MEASURE:-0} == 1 ]]; then
    for expire in 1 0; do
        docker run --rm --name "$name-test" --network "$name" --entrypoint /tools/qualify \
          -v "$work/tools:/tools:ro" -v "$work/test:/test:ro" -e GOMAXPROCS=4 \
          -e CARABINER_FIXTURE=nine -e CARABINER_EXPIRE="$expire" \
          "$store" -test.v -test.run '^TestScopeQualification$' -test.timeout=12m
    done
    python3 integration/scale/leaders.py check --tls "$work/test/operator" --name "$name" "${positions[@]}"
    exit 0
fi

docker run --name "$name-test" --network "$name" --entrypoint /tools/check \
    -v "$work/tools:/tools:ro" -v "$work/test:/test:ro" -v "$work/sync:/sync" \
    "$store" -test.v -test.timeout=4m -test.run '^TestNineStores$' &
job=$!
for ((n=0;n<900;n++)); do
    if [[ -f "$work/sync/active" ]]; then break; fi
    if ! kill -0 "$job" 2>/dev/null; then wait "$job"; exit 1; fi
    sleep .1
done
test -f "$work/sync/active"
python3 integration/scale/leaders.py shift --tls "$work/test/operator" --name "$name" "${positions[@]}"
touch "$work/sync/moved"
wait "$job"
python3 integration/scale/leaders.py check --tls "$work/test/operator" --name "$name" "${positions[@]}"
