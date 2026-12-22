#!/usr/bin/env bash
# Disposable qualification only. No issuer key or application key goes to Kubernetes.
set -euo pipefail
umask 077
if [[ $# -ne 4 ]]; then
  echo "usage: $0 KUBE_CONTEXT NAMESPACE RELEASE NEW_DIRECTORY" >&2
  exit 2
fi
context=$1 ns=$2 release=$3 dir=$4
[[ $ns =~ ^[a-z0-9][a-z0-9-]*$ && $release =~ ^[a-z][a-z0-9-]{0,39}$ ]]
k=(kubectl --context "$context" --namespace "$ns")
"${k[@]}" get namespace "$ns" >/dev/null
mkdir -m 700 "$dir"
cd "$dir"
if [[ -n ${CA_POOL:-} ]]; then
  : "${CA_PROJECT:?}" "${CA_LOCATION:?}" "${CA_BUNDLE:?absolute path to the test root PEM file}"
  [[ -s "$CA_BUNDLE" && $CA_BUNDLE = /* ]]
fi
issuer() {
  if [[ -n ${CA_POOL:-} && $1 != stores ]]; then
    cp "$CA_BUNDLE" "$1.pem"
  else
    openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days 2 \
      -subj "/CN=$ns-$1" -config /dev/null -addext 'basicConstraints=critical,CA:TRUE,pathlen:0' \
      -addext 'keyUsage=critical,keyCertSign,cRLSign' -keyout "$1.key" -out "$1.pem"
  fi
}
leaf() {
  local role=$1 ca=$2 usage=$3 sans=$4
  mkdir "$role"
  openssl req -new -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes \
    -subj "/CN=$role" -config /dev/null -addext 'basicConstraints=critical,CA:FALSE' \
    -addext 'keyUsage=critical,digitalSignature' -addext "extendedKeyUsage=$usage" \
    -addext "subjectAltName=$sans" -keyout "$role/key.pem" -out "$role/request.csr"
  if [[ -n ${CA_POOL:-} && $ca != stores ]]; then
    gcloud privateca certificates create --project="$CA_PROJECT" --issuer-location="$CA_LOCATION" \
      --issuer-pool="$CA_POOL" --csr="$role/request.csr" --cert-output-file="$role/cert.pem" --validity=P1D
  else
    openssl x509 -req -in "$role/request.csr" -copy_extensions copy -days 1 \
      -CA "$ca.pem" -CAkey "$ca.key" -set_serial "0x$(openssl rand -hex 16)" -out "$role/cert.pem"
  fi
  openssl verify -CAfile "$ca.pem" -untrusted "$role/cert.pem" "$role/cert.pem"
}
secret() {
  local role=$1
  shift
  "${k[@]}" create secret generic "$release-$role-tls" \
    --from-file="$role/cert.pem" --from-file="$role/key.pem" "$@"
}
# Google CA Service rejects the single-label authorities in the mandatory
# hitch://store and hitch://coordinator URI SANs. Isolate that trust domain.
issuer stores
issuer clients
issuer serving
dns="$release.$ns.svc.cluster.local"
for id in 1 2 3; do
  leaf "store-$id" stores serverAuth,clientAuth \
    "DNS:$release-store-$id-0.$release-peer.$ns.svc.cluster.local,URI:hitch://store/$id"
done
for product in whistle searchlight flashlight; do
  leaf "$product" stores clientAuth "URI:hitch://coordinator/$product"
done
if [[ -n ${PRIVATE_DNS:-} ]]; then
  [[ $PRIVATE_DNS =~ ^[a-z0-9.-]+$ ]]
  dns="$dns,DNS:$PRIVATE_DNS"
fi
leaf server serving serverAuth "DNS:$dns"
for role in probe app; do
  leaf "$role" clients clientAuth "URI:spiffe://carabiner.local/$role"
  cp serving.pem "$role/ca.pem"
done
openssl rand 32 > cursor
openssl rand -hex 16 | tr -d '\n' > incarnation
"${k[@]}" create secret generic "$release-cluster" --from-file=incarnation
for role in store-1 store-2 store-3 whistle searchlight flashlight; do
  secret "$role" --from-file=ca.pem=stores.pem
done
secret server --from-file=client-ca.pem=clients.pem --from-file=probe-ca.pem=clients.pem --from-file=cursor
secret probe --from-file=probe/ca.pem
