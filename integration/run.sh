#!/usr/bin/env bash
# Standalone comparison and external Go consumer on a disposable Hitch cluster.
set -euo pipefail
umask 077
cd "$(dirname "$0")"
[[ $(docker context inspect --format '{{.Endpoints.docker.Host}}') = unix://* ]]
[[ -z ${DOCKER_HOST:-} || $DOCKER_HOST = unix://* ]]
kind="${1:-both}"
[[ "$kind" = shared || "$kind" = standalone || "$kind" = both ]]
work=$(mktemp -d "$PWD/job.XXXXXXXX")
name="hosting-$(openssl rand -hex 8)"
image=ghcr.io/anaregdesign/hitch-store@sha256:0af45d2edc42ff36050e1817cfb1a91df72153be376328857b5c8579f3d0fe27
cleanup() {
    local result=$?
    trap - EXIT
    if [[ $result != 0 ]]; then
        docker logs "$name-1" --tail=8 2>&1 || true
    fi
    docker rm -fv "$name-check" >/dev/null 2>&1 || true
    for n in 1 2 3; do docker rm -fv "$name-$n" >/dev/null 2>&1 || true; done
    if docker network inspect "$name" >/dev/null 2>&1; then docker network rm "$name" >/dev/null || result=1; fi
    rm -rf -- "$work"
    echo "Cleaned fixture $name"
    exit "$result"
}
trap cleanup EXIT
trap 'exit 130' INT TERM
export CGO_ENABLED=0 GOOS=linux
GOARCH=$(docker version --format '{{.Server.Arch}}')
export GOARCH
mkdir -m755 "$work/tools" "$work/client"
if [[ "$kind" != shared ]]; then
 for p in whistle searchlight flashlight; do
   go build -o "$work/tools/$p" "github.com/anaregdesign/$p/server/cmd/$p"
 done
fi
if [[ -n ${CARABINER_BINARY:-} ]]; then
  cp "$CARABINER_BINARY" "$work/tools/carabiner"
else
  go build -o "$work/tools/carabiner" ../cmd/carabiner
fi
clients=${CARABINER_TEST_CLIENTS:-$work/clients}
if [[ ! -d "$clients/whistle" ]]; then bash node.sh "$clients"; fi
cp clients.mjs "$clients/"
chmod 644 "$clients/clients.mjs"
go test -c -o "$work/tools/check" .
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
for n in 1 2 3; do leaf "store-$n" serverAuth,clientAuth "DNS:store-$n,URI:hitch://store/$n"; done
for p in whistle searchlight flashlight; do leaf "client/$p-store" clientAuth "URI:hitch://coordinator/$p-fixture"; done
ca endpoint
leaf client/server serverAuth IP:127.0.0.1,DNS:localhost
for p in whistle searchlight flashlight; do
    ca "$p"
    leaf "client/$p" clientAuth "URI:spiffe://$p.test/app"
    leaf "client/$p-metrics" clientAuth "URI:spiffe://$p.test/metrics"
    leaf "client/$p-reader" clientAuth "URI:spiffe://$p.test/reader"
    leaf "client/$p-duplicate" clientAuth "URI:spiffe://$p.test/app,URI:spiffe://$p.test/app"
    leaf "client/$p-none" clientAuth "DNS:localhost"
    if [[ "$p" = whistle ]]; then
        leaf client/pull clientAuth URI:spiffe://whistle.test/pull
        leaf client/ops clientAuth URI:spiffe://whistle.test/ops
        leaf client/wrong-searchlight clientAuth URI:spiffe://searchlight.test/app
        leaf client/wrong-searchlight-metrics clientAuth URI:spiffe://searchlight.test/metrics
        leaf client/wrong-flashlight clientAuth URI:spiffe://flashlight.test/app
        leaf client/wrong-flashlight-metrics clientAuth URI:spiffe://flashlight.test/metrics
    elif [[ "$p" = flashlight ]]; then
        leaf client/wrong-whistle clientAuth URI:spiffe://whistle.test/app
        leaf client/wrong-whistle-metrics clientAuth URI:spiffe://whistle.test/metrics
    fi
done
openssl rand 32 > "$work/client/cursor"
cat > "$work/client/policy.json" <<'POLICY'
[
 {"keyspace":"whistle.flint","id":"jobs","partitions":1,"publishers":["whistle-fixture"],"groups":{"pull":["whistle-fixture"]},"retention_bytes":1048576,"retain_until_ack":true},
 {"keyspace":"whistle.flint","id":"retry-pull","partitions":1,"publishers":["whistle-fixture"],"groups":{"pull":["whistle-fixture"]},"retention_bytes":1048576,"retain_until_ack":true},
 {"keyspace":"whistle.flint","id":"batch","partitions":1,"publishers":["whistle-fixture"],"groups":{"dispatch":["whistle-fixture"]},"retention_bytes":1048576,"retain_until_ack":true},
 {"keyspace":"whistle.flint","id":"retry-dispatch","partitions":1,"publishers":["whistle-fixture"],"groups":{"dispatch":["whistle-fixture"]},"retention_bytes":1048576,"retain_until_ack":true},
 {"keyspace":"whistle.shop","id":"jobs","partitions":2,"publishers":["whistle-fixture"],"groups":{"pull":["whistle-fixture"]},"retention_bytes":1048576,"retain_until_ack":true},
 {"keyspace":"whistle.shop","id":"retry-pull","partitions":2,"publishers":["whistle-fixture"],"groups":{"pull":["whistle-fixture"]},"retention_bytes":1048576,"retain_until_ack":true},
 {"keyspace":"searchlight.flint","id":"searchlight-maintenance","partitions":1,"publishers":["searchlight-fixture"],"groups":{"searchlight-maintain":["searchlight-fixture"]},"retention_bytes":1048576,"retention_millis":3600000},
 {"keyspace":"flashlight.flint","id":"changes","partitions":1,"publishers":["flashlight-fixture"],"groups":{"flashlight-projections":["flashlight-fixture"],"external":["flashlight-fixture"]},"retention_bytes":1048576,"retain_until_ack":true}
POLICY
searchlight_grants=""
for n in {0..30}; do
 printf ',\n {"keyspace":"searchlight.n%s","id":"searchlight-maintenance","partitions":1,"publishers":["searchlight-fixture"],"groups":{"searchlight-maintain":["searchlight-fixture"]},"retention_bytes":1048576,"retention_millis":3600000}' "$n" >> "$work/client/policy.json"
 searchlight_grants+=",coordinator/searchlight-fixture=searchlight.n$n"
done
printf '\n]\n' >> "$work/client/policy.json"
cp ../internal/host/testdata/roles.txt "$work/client/roles.txt"
chmod 644 "$work/client/cursor" "$work/client/policy.json" "$work/client/roles.txt"
incarnation=$(openssl rand -hex 16)
echo "Starting isolated 3-Store fixture $name with $kind"
docker network create --internal --subnet "${CHECK_SUBNET:-10.222.163.0/28}" "$name" >/dev/null
for n in 1 2 3; do
 docker run -d --name "$name-$n" --network "$name" --network-alias "store-$n" \
  --env "HITCH_STORE_ID=$n" --env HITCH_STORE_BOOTSTRAP=true \
  --env HITCH_STORE_SEEDS=1=https://store-1:8443,2=https://store-2:8443,3=https://store-3:8443 \
  --env "HITCH_STORE_KEYSPACE_GRANTS=coordinator/whistle-fixture=whistle.flint,coordinator/whistle-fixture=whistle.shop,coordinator/searchlight-fixture=searchlight.flint,coordinator/flashlight-fixture=flashlight.flint,coordinator/searchlight-fixture=searchlight.shop,coordinator/searchlight-fixture=searchlight.blog$searchlight_grants" \
  --env "HITCH_CLUSTER_INCARNATION=$incarnation" --env HITCH_STORE_DATA_DIR=/var/lib/hitch \
  --env HITCH_TLS_CA_FILE=/tls/ca.pem --env HITCH_TLS_CERT_FILE=/tls/cert.pem --env HITCH_TLS_KEY_FILE=/tls/key.pem \
  --env "HITCH_STORE_MESSAGING=$(cat "$work/client/policy.json")" \
  --volume "$work/store-$n:/tls:ro" --volume /var/lib/hitch "$image" >/dev/null
done
test_run='^TestCombined$'
if [[ ${CARABINER_TEST_CASE:-} = searchlight-host ]]; then
  test_run='^TestCombined$/^searchlight-host$'
elif [[ ${CARABINER_TEST_CASE:-} = flashlight-workers && $kind = shared ]]; then
  test_run='^TestCombined$/^flashlight-workers$'
elif [[ ${CARABINER_TEST_CASE:-} = flashlight-handoff && $kind = shared ]]; then
  test_run='^TestFlashlightHandoff$'
elif [[ -n ${CARABINER_TEST_CASE:-} ]]; then
  echo "Unknown CARABINER_TEST_CASE" >&2
  exit 1
fi
docker run --rm --name "$name-check" --network "$name" --read-only --tmpfs /tmp --env "RUN_MODE=$kind" \
  --volume "$work/client:/test:ro" --volume "$work/tools:/tools:ro" \
  --volume "$clients:/clients:ro" --user 65532:65532 --entrypoint /tools/check node@sha256:57701ab7c5e907b8a28c043c4ae5dad66156fc2016bc05602f07d688cf2c0202 -test.v -test.timeout=300s -test.run="$test_run" | tee "$work/result"
if [[ ${CARABINER_TEST_CASE:-} = flashlight-handoff ]]; then
  grep -q '^--- PASS: TestFlashlightHandoff ' "$work/result"
else
  grep -q '^--- PASS: TestCombined ' "$work/result"
fi
if [[ ${CARABINER_TEST_CASE:-} = flashlight-handoff ]]; then
  :
elif [[ ${CARABINER_TEST_CASE:-} = searchlight-host ]]; then
  grep -Fq -- '--- PASS: TestCombined/searchlight-host (' "$work/result"
elif [[ ${CARABINER_TEST_CASE:-} = flashlight-workers ]]; then
  grep -Fq -- '--- PASS: TestCombined/flashlight-workers (' "$work/result"
elif [[ "$kind" = both ]]; then
  for caseName in standalone shared switch-back; do grep -Fq -- "--- PASS: TestCombined/$caseName (" "$work/result"; done
else
  grep -Fq -- "--- PASS: TestCombined/$kind (" "$work/result"
fi
